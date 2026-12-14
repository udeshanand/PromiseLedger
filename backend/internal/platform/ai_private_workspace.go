package platform

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/promiseledger/promiseledger/backend/internal/ai"
)

type privateSourceInput struct {
	Operation  string `json:"operation,omitempty"`
	DocumentID string `json:"document_id,omitempty"`
	Page       int    `json:"page,omitempty"`
	Start      int    `json:"start,omitempty"`
	End        int    `json:"end,omitempty"`
}

func (s *Server) privateSource(r *http.Request, actor, text string, input privateSourceInput) (string, ai.SourceBinding, error) {
	binding := ai.SourceBinding{Operation: input.Operation}
	if input.Operation == "generate" && input.DocumentID == "" && input.Page == 0 && input.Start == 0 && input.End == 0 {
		return text, binding, nil
	}
	if input.Operation != "extract" || text != "" {
		return "", binding, invalid("Choose a document or supply a requirements brief.")
	}
	d, err := s.readOwnedDocument(r, actor, input.DocumentID)
	if err != nil {
		return "", binding, err
	}
	if !strings.EqualFold(d.Agreement, r.PathValue("id")) {
		return "", binding, inaccessible()
	}
	pages, err := s.readDocumentPages(r.Context(), d)
	if err != nil {
		return "", binding, err
	}
	if _, err := s.readOwnedDocument(r, actor, d.ID); err != nil {
		return "", binding, err
	}
	pageIndex := 0
	if d.Media == "application/pdf" {
		pageIndex = input.Page - 1
	} else if input.Page != 0 {
		return "", binding, invalid("TXT documents have no page number.")
	}
	if pageIndex < 0 || pageIndex >= len(pages) {
		return "", binding, invalid("Select an available PDF page.")
	}
	runes := []rune(pages[pageIndex])
	start, end := input.Start, input.End
	if start == 0 && end == 0 {
		end = len(runes)
	}
	if len(runes) == 0 {
		return "", binding, ai.ErrDocumentEmpty
	}
	if start < 0 || end <= start || end > len(runes) {
		return "", binding, invalid("Select an excerpt within the page.")
	}
	if (start > 0 && runes[start-1] != '\n') || (end < len(runes) && runes[end] != '\n') {
		return "", binding, invalid("Select complete lines so citations address the original document.")
	}
	return string(runes[start:end]), ai.SourceBinding{
		Operation: input.Operation, DocumentID: d.ID, DocumentSHA256: d.SHA256,
		Page: input.Page, Start: start, End: end,
	}, nil
}

func lockPrivateMembership(ctx context.Context, tx pgx.Tx, agreement string, both bool) error {
	var locked bool
	err := tx.QueryRow(ctx, `SELECT public.lock_agreement_membership($1,$2)`, agreement, both).Scan(&locked)
	if err == nil && !locked {
		return inaccessible()
	}
	return err
}

func privateInferenceAllowed(ctx context.Context, tx pgx.Tx, actor, provider string) (string, error) {
	var revision string
	query := `SELECT '' FROM public.user_ai_preferences WHERE user_id=$1 AND provider=$2 FOR SHARE`
	if ai.CloudModel(provider) != "" {
		query = `SELECT cloud_revision::text FROM public.user_ai_preferences WHERE user_id=$1 AND provider=$2 FOR SHARE`
	}
	err := tx.QueryRow(ctx, query, actor, provider).Scan(&revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ai.Unavailable
	}
	return revision, err
}

func checkPrivatePreference(ctx context.Context, tx pgx.Tx, actor, provider, expected string) error {
	revision, err := privateInferenceAllowed(ctx, tx, actor, provider)
	if err != nil {
		return err
	}
	if revision != expected {
		return ai.StalePreview
	}
	return nil
}

func (s *Server) bindCloudSource(r *http.Request, actor string, binding *ai.SourceBinding, selection aiSelection) error {
	binding.Provider, binding.Model = selection.Provider, selection.Model
	return s.transact(r, actor, func(tx pgx.Tx) error {
		ctx, agreement := r.Context(), r.PathValue("id")
		if err := lockPrivateMembership(ctx, tx, agreement, true); err != nil {
			return err
		}
		revision, err := privateInferenceAllowed(ctx, tx, actor, selection.Provider)
		if err != nil {
			return err
		}
		status, revisions, err := readCloudConsent(ctx, tx, agreement, actor, selection.Provider)
		if err != nil {
			return err
		}
		if !status.Both {
			return apiFailure{403, "cloud_consent_required", "Both agreement parties must allow this provider before you can send content."}
		}
		binding.Consent, binding.Preference = revisions, revision
		return nil
	})
}

func checkBoundDocument(ctx context.Context, tx pgx.Tx, actor, agreement string, binding ai.SourceBinding) error {
	if binding.DocumentID == "" {
		return nil
	}
	document, err := ownedDocument(ctx, tx, actor, binding.DocumentID, true)
	if err != nil {
		return err
	}
	if !strings.EqualFold(document.Agreement, agreement) || document.SHA256 != binding.DocumentSHA256 {
		return ai.StalePreview
	}
	return nil
}

func (s *Server) previewPrivateSource(w http.ResponseWriter, r *http.Request, actor, text string, source privateSourceInput, selection aiSelection) {
	if !s.cfg.PrivateAIEnabled {
		s.failPrivate(w, r, inaccessible())
		return
	}
	service, err := s.privateService(selection)
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	var binding ai.SourceBinding
	if selection.Provider == "" {
		err = s.transact(r, actor, func(tx pgx.Tx) error {
			return checkPrivatePreference(r.Context(), tx, actor, "ollama", "")
		})
	}
	if err == nil {
		text, binding, err = s.privateSource(r, actor, text, source)
	}
	if err == nil && selection.Provider != "" {
		err = s.bindCloudSource(r, actor, &binding, selection)
	}
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	preview, err := service.PreviewBound(actor, r.PathValue("id"), text, binding)
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	writeJSON(w, 200, preview)
}

type privateRun struct {
	ID         string    `json:"id"`
	Operation  string    `json:"operation"`
	Status     string    `json:"status"`
	Model      string    `json:"model"`
	Provider   string    `json:"provider"`
	ArtifactID *string   `json:"artifact_id"`
	StartedAt  time.Time `json:"started_at"`
	Failure    *string   `json:"failure_code,omitempty"`
}

type privateRunResult struct {
	ai.Result
	RunID      string `json:"run_id"`
	ArtifactID string `json:"artifact_id"`
}

func (s *Server) replayPrivateRun(r *http.Request, actor, key, previewID, digest string, binding ai.SourceBinding) (result privateRunResult, found bool, err error) {
	agreement := r.PathValue("id")
	err = s.transact(r, actor, func(tx pgx.Tx) error {
		var previous, status, priorDigest, provider string
		var source privateSourceInput
		var failure, artifactID *string
		var content, usage []byte
		err := tx.QueryRow(r.Context(), `
			SELECT r.id::text,r.status,r.failure_code,r.model,r.operation,r.source_sha256,r.provider,
				coalesce(r.document_id::text,''),coalesce(r.source_page,0),r.source_start,coalesce(r.source_end,0),
				a.id::text,a.content,r.usage
			FROM public.ai_execution_runs r LEFT JOIN public.ai_generated_artifacts a ON a.run_id=r.id
			WHERE r.agreement_id=$1 AND r.requester_id=$2 AND r.idempotency_key=$3
			AND public.actor_is_agreement_member(r.agreement_id)
			AND (r.document_id IS NULL OR EXISTS(SELECT 1 FROM public.documents d WHERE d.id=r.document_id AND d.deleting_at IS NULL))`,
			agreement, actor, key).Scan(&previous, &status, &failure, &result.Model, &source.Operation, &priorDigest, &provider,
			&source.DocumentID, &source.Page, &source.Start, &source.End, &artifactID, &content, &usage)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		if provider != "ollama" || binding.Provider != "" {
			return conflict("That request was already admitted. Check your private history.")
		}
		if strings.ReplaceAll(previous, "-", "") != previewID || priorDigest != digest ||
			source != (privateSourceInput{Operation: binding.Operation, DocumentID: binding.DocumentID, Page: binding.Page, Start: binding.Start, End: binding.End}) {
			return conflict("Idempotency-Key was reused with different extraction input.")
		}
		if status == "failed" && failure != nil {
			return ai.Failure(*failure)
		}
		if status != "succeeded" || artifactID == nil {
			return conflict("This extraction was already admitted. Check your private history.")
		}
		if json.Unmarshal(content, &result.Extraction) != nil || json.Unmarshal(usage, &result.Usage) != nil {
			return ai.Unavailable
		}
		result.RunID, result.ArtifactID = previewID, *artifactID
		return nil
	})
	return
}

func (s *Server) runPrivateSource(w http.ResponseWriter, r *http.Request, actor string, input aiRequest) {
	if !s.cfg.PrivateAIEnabled {
		s.failPrivate(w, r, inaccessible())
		return
	}
	service, err := s.privateService(input.aiSelection)
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	provider := "ollama"
	if input.Provider != "" {
		provider = input.Provider
		if !ai.ValidAPIKey(input.APIKey) {
			s.failPrivate(w, r, ai.InvalidKey)
			return
		}
	} else if input.APIKey != "" {
		s.failPrivate(w, r, invalid("Choose a cloud provider before supplying an API key."))
		return
	}
	key := r.Header.Get("Idempotency-Key")
	_, hexErr := hex.DecodeString(input.PreviewID)
	if hexErr != nil || len(key) < 8 || len(key) > 200 || strings.TrimSpace(key) != key || (input.APIKey != "" && strings.Contains(key, input.APIKey)) {
		s.failPrivate(w, r, invalid("A valid preview and Idempotency-Key are required."))
		return
	}
	text, binding, err := s.privateSource(r, actor, input.Text, input.privateSourceInput)
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	text, err = ai.NormalizeSource(text)
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	if input.Provider != "" {
		if strings.Contains(text, input.APIKey) {
			s.failPrivate(w, r, invalid("Remove the API key from the source before processing."))
			return
		}
		if err := s.bindCloudSource(r, actor, &binding, input.aiSelection); err != nil {
			s.failPrivate(w, r, err)
			return
		}
	}
	hash := sha256.Sum256([]byte(text))
	replay, found, err := s.replayPrivateRun(r, actor, key, input.PreviewID, hex.EncodeToString(hash[:]), binding)
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	if found {
		writeJSON(w, 200, replay)
		return
	}
	agreement := r.PathValue("id")
	ctx, cancel := inferenceContext(r.Context())
	defer cancel()
	reserved := false
	reserve := func(model, hash string) error {
		req := r.WithContext(ctx)
		err := s.transact(req, actor, func(tx pgx.Tx) error {
			if err := lockPrivateMembership(ctx, tx, agreement, binding.Provider != ""); err != nil {
				return err
			}
			if err := checkPrivatePreference(ctx, tx, actor, provider, binding.Preference); err != nil {
				return err
			}
			if err := checkBoundDocument(ctx, tx, actor, agreement, binding); err != nil {
				return err
			}
			if binding.Provider != "" {
				if err := checkCloudConsent(ctx, tx, agreement, actor, binding); err != nil {
					return err
				}
				if err := consumeCloudAttempt(ctx, tx, actor); err != nil {
					return err
				}
			}
			tag, err := tx.Exec(ctx, `INSERT INTO public.ai_execution_runs
				(id,agreement_id,requester_id,operation,idempotency_key,document_id,model,source_sha256,source_page,source_start,source_end,schema_version,provider,status)
				VALUES($1,$2,$3,$4,$5,NULLIF($6,'')::uuid,$7,$8,NULLIF($9,0),$10,NULLIF($11,0),$12,$13,'admitted') ON CONFLICT DO NOTHING`,
				input.PreviewID, agreement, actor, binding.Operation, key, binding.DocumentID, model, hash, binding.Page, binding.Start, binding.End, ai.SchemaVersion, provider)
			if err == nil && tag.RowsAffected() != 1 {
				err = conflict("This extraction was already admitted. Check your private history.")
			}
			return err
		})
		reserved = err == nil
		if reserved && binding.Provider != "" {
			return s.transact(req, actor, func(tx pgx.Tx) error {
				if err := lockPrivateMembership(ctx, tx, agreement, true); err != nil {
					return err
				}
				if err := checkPrivatePreference(ctx, tx, actor, provider, binding.Preference); err != nil {
					return err
				}
				if err := checkBoundDocument(ctx, tx, actor, agreement, binding); err != nil {
					return err
				}
				return checkCloudConsent(ctx, tx, agreement, actor, binding)
			})
		}
		return err
	}
	var result ai.Result
	var inferenceErr error
	if binding.Provider == "" {
		result, inferenceErr = service.RunBound(ctx, actor, agreement, input.PreviewID, text, binding, reserve)
	} else {
		result, inferenceErr = service.RunBoundWith(ctx, actor, agreement, input.PreviewID, text, binding,
			s.cloud.Provider(provider, input.APIKey), reserve)
		input.APIKey = ""
	}
	if !reserved {
		s.failPrivate(w, r, inferenceErr)
		return
	}
	var artifactID string
	err = s.transact(r, actor, func(tx pgx.Tx) error {
		if err := lockPrivateMembership(r.Context(), tx, agreement, binding.Provider != ""); err != nil {
			return err
		}
		if err := checkBoundDocument(r.Context(), tx, actor, agreement, binding); err != nil {
			return err
		}
		if inferenceErr == nil {
			inferenceErr = checkPrivatePreference(r.Context(), tx, actor, provider, binding.Preference)
			if inferenceErr == nil && binding.Provider != "" {
				inferenceErr = checkCloudConsent(r.Context(), tx, agreement, actor, binding)
			}
		}
		if inferenceErr != nil {
			var code ai.Failure
			if !errors.As(inferenceErr, &code) {
				code = ai.Unavailable
			}
			_, err := tx.Exec(r.Context(), `UPDATE public.ai_execution_runs SET status='failed',failure_code=$4,finished_at=now()
				WHERE id=$1 AND agreement_id=$2 AND requester_id=$3 AND status='admitted'`, input.PreviewID, agreement, actor, code)
			return err
		}
		content, err := json.Marshal(result.Extraction)
		if err != nil {
			return err
		}
		usage, err := json.Marshal(result.Usage)
		if err != nil {
			return err
		}
		_, err = tx.Exec(r.Context(), `UPDATE public.ai_execution_runs SET status='succeeded',finished_at=now(),usage=$4
			WHERE id=$1 AND agreement_id=$2 AND requester_id=$3 AND status='admitted'`, input.PreviewID, agreement, actor, usage)
		if err != nil {
			return err
		}
		return tx.QueryRow(r.Context(), `INSERT INTO public.ai_generated_artifacts(agreement_id,run_id,owner_id,content)
			VALUES($1,$2,$3,$4) RETURNING id::text`, agreement, input.PreviewID, actor, content).Scan(&artifactID)
	})
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	if inferenceErr != nil {
		s.failPrivate(w, r, inferenceErr)
		return
	}
	writeJSON(w, 201, privateRunResult{Result: result, RunID: input.PreviewID, ArtifactID: artifactID})
}

func (s *Server) listPrivateRuns(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.requireAIMember(w, r)
	if !ok {
		return
	}
	before := r.URL.Query().Get("before")
	if before != "" && !validID(before) {
		s.failPrivate(w, r, invalid("Invalid history cursor."))
		return
	}
	items := []privateRun{}
	err := s.transact(r, actor, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT r.id::text,r.operation,
				CASE WHEN r.status='admitted' AND r.started_at < now()-interval '2 minutes' THEN 'unknown' ELSE r.status END,
				r.model,r.provider,a.id::text,r.started_at,r.failure_code
			FROM public.ai_execution_runs r LEFT JOIN public.ai_generated_artifacts a ON a.run_id=r.id
			WHERE r.agreement_id=$1 AND r.requester_id=$2 AND public.actor_is_agreement_member(r.agreement_id)
			AND (r.document_id IS NULL OR EXISTS(SELECT 1 FROM public.documents d WHERE d.id=r.document_id AND d.deleting_at IS NULL))
			AND ($3='' OR (r.started_at,r.id)<(SELECT started_at,id FROM public.ai_execution_runs
				WHERE id=NULLIF($3,'')::uuid AND agreement_id=$1 AND requester_id=$2))
			ORDER BY r.started_at DESC,r.id DESC LIMIT 51`, r.PathValue("id"), actor, before)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item privateRun
			if err := rows.Scan(&item.ID, &item.Operation, &item.Status, &item.Model, &item.Provider, &item.ArtifactID, &item.StartedAt, &item.Failure); err != nil {
				return err
			}
			items = append(items, item)
		}
		return rows.Err()
	})
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	var next string
	if len(items) > 50 {
		items = items[:50]
		next = items[49].ID
	}
	writeJSON(w, 200, map[string]any{"items": items, "next_cursor": next})
}

func (s *Server) aiPreferences(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.privateActor(w, r)
	if !ok {
		return
	}
	preference := "disabled"
	if r.Method == http.MethodPut {
		var input struct {
			Provider string `json:"provider"`
		}
		if !parseAIRequest(w, r, &input) {
			return
		}
		preference = input.Provider
		if preference != "disabled" && preference != "ollama" && (s.cloud == nil || ai.CloudModel(preference) == "") {
			s.failPrivate(w, r, invalid("Choose one of the available processing modes."))
			return
		}
	}
	err := s.transact(r, actor, func(tx pgx.Tx) error {
		if r.Method == http.MethodPut {
			if _, err := tx.Exec(r.Context(), `INSERT INTO public.profiles(id) VALUES($1) ON CONFLICT DO NOTHING`, actor); err != nil {
				return err
			}
			_, err := tx.Exec(r.Context(), `INSERT INTO public.user_ai_preferences(user_id,provider) VALUES($1,$2)
				ON CONFLICT(user_id) DO UPDATE SET provider=excluded.provider`, actor, preference)
			return err
		}
		return tx.QueryRow(r.Context(), `SELECT coalesce((SELECT provider FROM public.user_ai_preferences WHERE user_id=$1),'disabled')`, actor).Scan(&preference)
	})
	if err != nil {
		s.failPrivate(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]string{"provider": preference})
}
