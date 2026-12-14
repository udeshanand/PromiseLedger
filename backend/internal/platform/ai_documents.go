package platform

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/promiseledger/promiseledger/backend/internal/ai"
	"github.com/promiseledger/promiseledger/backend/internal/storage"
)

type privateDocument struct {
	ID        string    `json:"id"`
	Agreement string    `json:"-"`
	Filename  string    `json:"filename"`
	Media     string    `json:"media_type"`
	Size      int64     `json:"size_bytes"`
	SHA256    string    `json:"sha256"`
	Parser    string    `json:"parser_version"`
	Status    string    `json:"parser_status"`
	Created   time.Time `json:"uploaded_at"`
	Deleting  bool      `json:"deletion_pending,omitempty"`
}

const documentColumns = `id::text,agreement_id::text,original_filename,media_type,size_bytes,encode(sha256,'hex'),coalesce(parser_version,''),parser_status,uploaded_at,deleting_at IS NOT NULL`

func scanDocument(row pgx.Row) (privateDocument, error) {
	var d privateDocument
	err := row.Scan(&d.ID, &d.Agreement, &d.Filename, &d.Media, &d.Size, &d.SHA256, &d.Parser, &d.Status, &d.Created, &d.Deleting)
	if errors.Is(err, pgx.ErrNoRows) {
		err = inaccessible()
	}
	return d, err
}

func ownedDocument(ctx context.Context, tx pgx.Tx, actor, id string, lock bool) (privateDocument, error) {
	if !validID(id) {
		return privateDocument{}, inaccessible()
	}
	query := `SELECT ` + documentColumns + ` FROM public.documents d
		WHERE id=$1 AND uploaded_by=$2 AND deleting_at IS NULL
		AND EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=d.agreement_id AND m.user_id=$2)`
	if lock {
		query += " FOR UPDATE"
	}
	return scanDocument(tx.QueryRow(ctx, query, id, actor))
}

func (s *Server) registerPrivateAIRoutes(mux *http.ServeMux) {
	for pattern, handler := range map[string]http.HandlerFunc{
		"GET /api/v1/agreements/{id}/documents":      s.listDocuments,
		"POST /api/v1/agreements/{id}/documents":     s.uploadDocument,
		"GET /api/v1/documents/{document}/text":      s.documentText,
		"GET /api/v1/documents/{document}/download":  s.downloadDocument,
		"DELETE /api/v1/documents/{document}":        s.deleteDocument,
		"GET /api/v1/agreements/{id}/ai/runs":        s.listPrivateRuns,
		"GET /api/v1/agreements/{id}/ai/artifacts":   s.listSharedSuggestions,
		"GET /api/v1/ai/artifacts/{artifact}":        s.getArtifact,
		"POST /api/v1/ai/artifacts/{artifact}/share": s.shareArtifact,
		"GET /api/v1/me/ai/preferences":              s.aiPreferences,
		"PUT /api/v1/me/ai/preferences":              s.aiPreferences,
		"GET /api/v1/agreements/{id}/ai/consent":     s.cloudConsent,
		"PUT /api/v1/agreements/{id}/ai/consent":     s.cloudConsent,
		"POST /api/v1/me/ai/connection":              s.cloudConnection,
	} {
		mux.Handle(pattern, s.verifier.Middleware(handler))
	}
}

func (s *Server) failPrivate(w http.ResponseWriter, r *http.Request, err error) {
	var failure apiFailure
	switch {
	case errors.As(err, &failure):
		writeError(w, r, failure.status, failure.code, failure.message, nil)
	case errors.Is(err, ai.ErrDocumentLimit):
		writeError(w, r, 413, "document_too_large", "The document exceeds the file or text processing limit.", nil)
	case errors.Is(err, ai.ErrDocumentEmpty):
		writeError(w, r, 422, "document_empty", "No selectable text was found. Scanned PDFs require OCR before import.", nil)
	case errors.Is(err, ai.ErrDocumentFormat):
		writeError(w, r, 422, "unsupported_document", "Use valid UTF-8 TXT or an unencrypted, static text PDF.", nil)
	case errors.Is(err, ai.ErrPDFUnavailable):
		writeError(w, r, 503, "pdf_unavailable", "Local PDF processing is unavailable. TXT import is still available.", nil)
	default:
		var inferenceFailure ai.Failure
		if errors.As(err, &inferenceFailure) {
			writeAIFailure(w, r, inferenceFailure)
			return
		}
		s.logger.Error("private AI operation failed", "request_id", requestID(r.Context()))
		writeError(w, r, 503, "private_ai_unavailable", "The private AI operation could not be completed.", nil)
	}
}

func (s *Server) privateActor(w http.ResponseWriter, r *http.Request) (string, bool) {
	w.Header().Set("Cache-Control", "no-store")
	p, err := s.actor(r)
	if err != nil {
		s.failPrivate(w, r, err)
	}
	return p.UserID, err == nil
}

func (s *Server) listDocuments(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.requireAIMember(w, r)
	if !ok {
		return
	}
	items := []privateDocument{}
	err := s.transact(r, actor, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT `+documentColumns+` FROM public.documents d
			WHERE agreement_id=$1 AND uploaded_by=$2
			AND EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=d.agreement_id AND m.user_id=$2)
			ORDER BY uploaded_at DESC,id DESC LIMIT 50`, r.PathValue("id"), actor)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			d, err := scanDocument(rows)
			if err != nil {
				return err
			}
			items = append(items, d)
		}
		return rows.Err()
	})
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	writeJSON(w, 200, items)
}

func documentUpload(r *http.Request) (string, string, []byte, error) {
	reader, err := r.MultipartReader()
	if err != nil {
		return "", "", nil, invalid("Upload one TXT or PDF file.")
	}
	part, err := reader.NextPart()
	if err != nil {
		return "", "", nil, invalid("Upload one TXT or PDF file.")
	}
	_, parameters, err := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
	name := parameters["filename"]
	media, _, mediaErr := mime.ParseMediaType(part.Header.Get("Content-Type"))
	if err != nil || mediaErr != nil || part.FormName() != "file" ||
		(media != "text/plain" && media != "application/pdf") ||
		strings.ContainsAny(name, "/\\:") || strings.ContainsFunc(name, unicode.IsControl) ||
		strings.ContainsFunc(name, func(r rune) bool { return unicode.Is(unicode.Bidi_Control, r) }) {
		return "", "", nil, ai.ErrDocumentFormat
	}
	data, err := io.ReadAll(io.LimitReader(part, storage.MaxUploadBytes+1))
	if err != nil || int64(len(data)) > storage.MaxUploadBytes {
		return "", "", nil, ai.ErrDocumentLimit
	}
	if _, err := reader.NextPart(); !errors.Is(err, io.EOF) {
		return "", "", nil, invalid("Upload exactly one file.")
	}
	if len(data) == 0 {
		return "", "", nil, ai.ErrDocumentEmpty
	}
	if storage.ValidateUpload(name, media, int64(len(data))) != nil {
		return "", "", nil, ai.ErrDocumentFormat
	}
	return name, media, data, nil
}

func (s *Server) uploadDocument(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.requireAIMember(w, r)
	if !ok {
		return
	}
	if s.objectStore == nil {
		s.failPrivate(w, r, apiFailure{503, "storage_unavailable", "Private document storage is unavailable."})
		return
	}
	name, media, data, err := documentUpload(r)
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	if _, err := ai.ParseDocument(r.Context(), media, data, s.cfg.PDFPython); err != nil {
		s.failPrivate(w, r, err)
		return
	}
	agreement := r.PathValue("id")
	hash := sha256.Sum256(data)
	var attempted, key string
	response, err := s.transactWrite(r, actor, "ai.document.upload:"+agreement,
		[]string{name, media, hex.EncodeToString(hash[:])}, func(tx pgx.Tx) (any, error) {
			if _, err := member(r.Context(), tx, agreement, actor); err != nil {
				return nil, err
			}
			if err := tx.QueryRow(r.Context(), `SELECT gen_random_uuid()::text`).Scan(&attempted); err != nil {
				return nil, err
			}
			key = storage.BuildObjectKey(agreement, attempted)
			if err := s.objectStore.Put(r.Context(), key, media, int64(len(data)), bytes.NewReader(data)); err != nil {
				return nil, err
			}
			_, err := tx.Exec(r.Context(), `INSERT INTO public.documents
				(id,agreement_id,object_key,original_filename,media_type,size_bytes,sha256,parser_status,parser_version,uploaded_by)
				VALUES($1,$2,$3,$4,$5,$6,$7,'READY',$8,$9)`,
				attempted, agreement, key, name, media, len(data), hash[:], ai.DocumentParserVersion, actor)
			return map[string]string{"id": attempted}, err
		})
	if err != nil {
		// In an ambiguous commit, keep the object if its row may have committed.
		if key != "" {
			cleanup, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			var exists bool
			checkErr := s.transact(r.WithContext(cleanup), actor, func(tx pgx.Tx) error {
				return tx.QueryRow(cleanup, `SELECT EXISTS(SELECT 1 FROM public.documents WHERE id=$1 AND uploaded_by=$2)`, attempted, actor).Scan(&exists)
			})
			if checkErr == nil && !exists {
				if deleter, ok := s.objectStore.(storage.ObjectDeleter); ok {
					_ = deleter.Delete(cleanup, key)
				}
			}
		}
		s.failPrivate(w, r, err)
		return
	}
	var saved struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(response, &saved); err != nil {
		s.failPrivate(w, r, err)
		return
	}
	d, err := s.readOwnedDocument(r, actor, saved.ID)
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	writeJSON(w, 201, d)
}

func (s *Server) readOwnedDocument(r *http.Request, actor, id string) (privateDocument, error) {
	var d privateDocument
	err := s.transact(r, actor, func(tx pgx.Tx) (err error) {
		d, err = ownedDocument(r.Context(), tx, actor, id, false)
		return err
	})
	return d, err
}

func (s *Server) readDocumentPages(ctx context.Context, d privateDocument) ([]string, error) {
	reader, ok := s.objectStore.(storage.ObjectReader)
	if !ok {
		return nil, apiFailure{503, "storage_unavailable", "Private document storage is unavailable."}
	}
	if d.Status != "READY" || d.Parser != ai.DocumentParserVersion {
		return nil, conflict("The document needs to be imported with the current parser.")
	}
	data, err := reader.Read(ctx, storage.BuildObjectKey(d.Agreement, d.ID), d.Size)
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256(data)
	if int64(len(data)) != d.Size || hex.EncodeToString(hash[:]) != d.SHA256 {
		return nil, conflict("The stored document content has changed.")
	}
	return ai.ParseDocument(ctx, d.Media, data, s.cfg.PDFPython)
}

func (s *Server) documentText(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.privateActor(w, r)
	if !ok {
		return
	}
	d, err := s.readOwnedDocument(r, actor, r.PathValue("document"))
	if err == nil {
		var pages []string
		pages, err = s.readDocumentPages(r.Context(), d)
		if err == nil {
			_, err = s.readOwnedDocument(r, actor, d.ID)
			if err == nil {
				writeJSON(w, 200, map[string]any{"document": d, "pages": pages})
				return
			}
		}
	}
	s.failPrivate(w, r, err)
}

func (s *Server) downloadDocument(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.privateActor(w, r)
	if !ok {
		return
	}
	var signed *url.URL
	var expiresAt time.Time
	err := s.transact(r, actor, func(tx pgx.Tx) error {
		d, err := ownedDocument(r.Context(), tx, actor, r.PathValue("document"), true)
		if err != nil {
			return err
		}
		if s.objectStore == nil {
			return apiFailure{503, "storage_unavailable", "Private document storage is unavailable."}
		}
		start := time.Now().UTC()
		raw, err := s.objectStore.CreateSignedDownloadURL(r.Context(), storage.BuildObjectKey(d.Agreement, d.ID), storage.SignedURLTTL)
		if err != nil {
			return err
		}
		signed, err = url.Parse(raw)
		if err != nil {
			return err
		}
		query := signed.Query()
		query.Set("download", d.Filename)
		signed.RawQuery = query.Encode()
		expiresAt = start.Add(storage.SignedURLTTL)
		return nil
	})
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"url": signed.String(), "expires_at": expiresAt})
}

func (s *Server) deleteDocument(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.privateActor(w, r)
	if !ok {
		return
	}
	id := r.PathValue("document")
	if !validID(id) {
		s.failPrivate(w, r, inaccessible())
		return
	}
	deleter, ok := s.objectStore.(storage.ObjectDeleter)
	if !ok {
		s.failPrivate(w, r, apiFailure{503, "storage_unavailable", "Private document storage is unavailable."})
		return
	}
	var agreement string
	err := s.transact(r, actor, func(tx pgx.Tx) error {
		err := tx.QueryRow(r.Context(), `SELECT agreement_id::text FROM public.documents d
			WHERE id=$1 AND uploaded_by=$2 AND public.actor_is_agreement_member(d.agreement_id) FOR UPDATE`, id, actor).Scan(&agreement)
		if errors.Is(err, pgx.ErrNoRows) {
			return inaccessible()
		}
		if err != nil {
			return err
		}
		var shared bool
		err = tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM public.ai_execution_runs r
			JOIN public.ai_generated_artifacts a ON a.run_id=r.id
			JOIN public.ai_shared_suggestions s ON s.artifact_id=a.id WHERE r.document_id=$1)`, id).Scan(&shared)
		if err != nil {
			return err
		}
		if shared {
			return conflict("A shared suggestion references this document.")
		}
		_, err = tx.Exec(r.Context(), `UPDATE public.documents SET deleting_at=coalesce(deleting_at,now()) WHERE id=$1 AND uploaded_by=$2`, id, actor)
		return err
	})
	if err == nil {
		err = deleter.Delete(r.Context(), storage.BuildObjectKey(agreement, id))
	}
	if err == nil {
		err = s.transact(r, actor, func(tx pgx.Tx) error {
			_, err := tx.Exec(r.Context(), `DELETE FROM public.documents WHERE id=$1 AND uploaded_by=$2 AND deleting_at IS NOT NULL`, id, actor)
			return err
		})
	}
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	w.WriteHeader(204)
}
