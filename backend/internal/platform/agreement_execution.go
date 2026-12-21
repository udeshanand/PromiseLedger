package platform

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/promiseledger/promiseledger/backend/internal/authorization"
	"github.com/promiseledger/promiseledger/backend/internal/canonical"
	"github.com/promiseledger/promiseledger/backend/internal/storage"
)

type obligationView struct {
	ID               string           `json:"id"`
	AgreementID      string           `json:"agreement_id"`
	VersionID        string           `json:"version_id"`
	TermKey          string           `json:"stable_term_key"`
	Description      string           `json:"description"`
	Criteria         []string         `json:"acceptance_criteria"`
	DueAt            *time.Time       `json:"due_at"`
	AmountMinor      int64            `json:"amount_minor"`
	State            string           `json:"state"`
	Risk             string           `json:"risk"`
	ResponsibleParty string           `json:"responsible_party"`
	ConfirmedMinor   int64            `json:"confirmed_minor"`
	Submissions      []submissionView `json:"submissions"`
	Payments         []paymentView    `json:"payments"`
}

func obligationRisk(state string, due *time.Time, now time.Time) string {
	if state == "SUPERSEDED" {
		return "SUPERSEDED"
	}
	if state == "ACCEPTED" {
		return "COMPLETE"
	}
	if due != nil && due.Before(now.UTC()) {
		return "OVERDUE"
	}
	return "ON_TRACK"
}

type submissionView struct {
	ID          string         `json:"id"`
	Revision    int            `json:"revision_no"`
	AuthorID    string         `json:"author_id"`
	Note        string         `json:"note"`
	SubmittedAt time.Time      `json:"submitted_at"`
	Decision    *string        `json:"decision"`
	Reason      string         `json:"reason"`
	Evidence    []evidenceView `json:"evidence"`
}
type evidenceView struct {
	ID         string    `json:"id"`
	Filename   string    `json:"filename"`
	MediaType  string    `json:"media_type"`
	Size       int64     `json:"size_bytes"`
	UploadedAt time.Time `json:"uploaded_at"`
}
type paymentView struct {
	ID             string    `json:"id"`
	Amount         int64     `json:"amount_minor"`
	Currency       string    `json:"currency"`
	Reference      string    `json:"reference"`
	State          string    `json:"state"`
	ReplacementOf  *string   `json:"replacement_of_payment_id"`
	CreatedAt      time.Time `json:"created_at"`
	CorrectionHash *string   `json:"correction_request_hash"`
}

func (s *Server) registerPhase3Routes(mux *http.ServeMux) {
	for _, route := range []struct {
		path string
		fn   http.HandlerFunc
	}{
		{"GET /api/v1/agreements/{id}/obligations", s.listObligations},
		{"POST /api/v1/obligations/{id}/submissions", s.createSubmission},
		{"POST /api/v1/submissions/{id}/review", s.reviewSubmission},
		{"POST /api/v1/obligations/{id}/evidence", s.uploadEvidence},
		{"GET /api/v1/evidence/{id}/download", s.downloadEvidence},
		{"POST /api/v1/obligations/{id}/payments", s.reportPayment},
		{"POST /api/v1/payments/{id}/confirm", s.confirmPayment},
		{"POST /api/v1/payments/{id}/corrections", s.createCorrection},
		{"POST /api/v1/payments/{id}/correction-approvals", s.approveCorrection},
		{"POST /api/v1/agreements/{id}/amendments", s.createAmendment},
		{"POST /api/v1/amendments/{id}/approve", s.approveAmendment},
		{"POST /api/v1/amendments/{id}/withdraw", s.withdrawAmendment},
		{"POST /api/v1/agreements/{id}/close", s.voteClose},
		{"GET /api/v1/agreements/{id}/activity", s.listActivity},
		{"GET /api/v1/agreements/{id}/report", s.report},
	} {
		mux.Handle(route.path, s.verifier.Middleware(route.fn))
	}
}

func (s *Server) listObligations(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id := r.PathValue("id")
	if !validID(id) {
		s.fail(w, r, inaccessible())
		return
	}
	result := make([]obligationView, 0)
	err = s.transact(r, p.UserID, func(tx pgx.Tx) error {
		if _, err := member(r.Context(), tx, id, p.UserID); err != nil {
			return err
		}
		rows, e := tx.Query(r.Context(), `SELECT o.id::text,o.agreement_id::text,v.id::text,t.stable_term_key,t.description,t.acceptance_criteria,t.due_at,t.amount_minor,o.state,m.party,COALESCE((SELECT sum(amount_minor) FROM public.payments p WHERE p.obligation_id=o.id AND p.state='CONFIRMED'),0) FROM public.obligations o JOIN public.terms t ON t.id=o.term_id AND t.agreement_id=o.agreement_id JOIN public.versions v ON v.id=t.version_id AND v.agreement_id=o.agreement_id JOIN public.memberships m ON m.agreement_id=o.agreement_id AND m.party='PROVIDER' WHERE o.agreement_id=$1 ORDER BY t.due_at NULLS LAST,o.created_at,o.id`, id)
		if e != nil {
			return e
		}
		defer rows.Close()
		now := time.Now().UTC()
		for rows.Next() {
			var x obligationView
			var c []byte
			if e = rows.Scan(&x.ID, &x.AgreementID, &x.VersionID, &x.TermKey, &x.Description, &c, &x.DueAt, &x.AmountMinor, &x.State, &x.ResponsibleParty, &x.ConfirmedMinor); e != nil {
				return e
			}
			x.DueAt = utcDeadline(x.DueAt)
			_ = json.Unmarshal(c, &x.Criteria)
			x.Risk = obligationRisk(x.State, x.DueAt, now)
			result = append(result, x)
		}
		if e = rows.Err(); e != nil {
			return e
		}
		rows.Close()
		for i := range result {
			result[i].Submissions = make([]submissionView, 0)
			result[i].Payments = make([]paymentView, 0)
			submissions, err := tx.Query(r.Context(), `SELECT id::text,revision_no,author_id::text,note,submitted_at,decision,COALESCE(reason,'') FROM public.submissions WHERE obligation_id=$1 ORDER BY revision_no`, result[i].ID)
			if err != nil {
				return err
			}
			for submissions.Next() {
				var sub submissionView
				if err = submissions.Scan(&sub.ID, &sub.Revision, &sub.AuthorID, &sub.Note, &sub.SubmittedAt, &sub.Decision, &sub.Reason); err != nil {
					submissions.Close()
					return err
				}
				result[i].Submissions = append(result[i].Submissions, sub)
			}
			if err = submissions.Err(); err != nil {
				submissions.Close()
				return err
			}
			submissions.Close()
			for j := range result[i].Submissions {
				sub := &result[i].Submissions[j]
				sub.Evidence = make([]evidenceView, 0)
				evidence, ee := tx.Query(r.Context(), `SELECT id::text,original_filename,media_type,size_bytes,uploaded_at FROM public.evidence WHERE submission_id=$1 ORDER BY uploaded_at,id`, sub.ID)
				if ee != nil {
					return ee
				}
				for evidence.Next() {
					var item evidenceView
					if ee = evidence.Scan(&item.ID, &item.Filename, &item.MediaType, &item.Size, &item.UploadedAt); ee != nil {
						evidence.Close()
						if ee = evidence.Err(); ee != nil {
							return ee
						}
						return ee
					}
					sub.Evidence = append(sub.Evidence, item)
				}
				evidence.Close()
				if ee = evidence.Err(); ee != nil {
					return ee
				}
			}
			payments, err := tx.Query(r.Context(), `SELECT id::text,amount_minor,currency,reference,state,replacement_of_payment_id::text,created_at,CASE WHEN correction_request_hash IS NULL THEN NULL ELSE encode(correction_request_hash,'hex') END FROM public.payments WHERE obligation_id=$1 ORDER BY created_at,id`, result[i].ID)
			if err != nil {
				return err
			}
			for payments.Next() {
				var payment paymentView
				if err = payments.Scan(&payment.ID, &payment.Amount, &payment.Currency, &payment.Reference, &payment.State, &payment.ReplacementOf, &payment.CreatedAt, &payment.CorrectionHash); err != nil {
					payments.Close()
					return err
				}
				result[i].Payments = append(result[i].Payments, payment)
			}
			if err = payments.Err(); err != nil {
				payments.Close()
				return err
			}
			payments.Close()
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, result)
}

func (s *Server) createSubmission(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	oid := r.PathValue("id")
	if !validID(oid) {
		s.fail(w, r, inaccessible())
		return
	}
	var in struct {
		Note        string   `json:"note"`
		EvidenceIDs []string `json:"evidence_ids"`
	}
	if err = decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	if len(in.Note) > 4000 || len(in.EvidenceIDs) > 20 {
		s.fail(w, r, invalid("Submission note or evidence list is too large."))
		return
	}
	for _, id := range in.EvidenceIDs {
		if !validID(id) {
			s.fail(w, r, invalid("Invalid evidence ID."))
			return
		}
	}
	var result map[string]any
	_, err = s.transactWrite(r, p.UserID, "submission.create:"+oid, in, func(tx pgx.Tx) (any, error) {
		var agreement, state, party string
		var rev int
		var agreementState string
		e := tx.QueryRow(r.Context(), `SELECT o.agreement_id::text,o.state,m.party,a.state FROM public.obligations o JOIN public.memberships m ON m.agreement_id=o.agreement_id AND m.user_id=$2 JOIN public.agreements a ON a.id=o.agreement_id WHERE o.id=$1 FOR UPDATE OF o,a`, oid, p.UserID).Scan(&agreement, &state, &party, &agreementState)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil, inaccessible()
		}
		if e != nil {
			return nil, e
		}
		if party != "PROVIDER" {
			return nil, apiFailure{403, "forbidden", "Only the provider can submit work."}
		}
		if agreementState != "ACTIVE" {
			return nil, conflict("Only active agreements accept submissions.")
		}
		if state != "PENDING" && state != "REVISION_REQUESTED" {
			return nil, conflict("Obligation is not accepting a submission.")
		}
		if e = tx.QueryRow(r.Context(), `SELECT revision FROM public.agreements WHERE id=$1 FOR UPDATE`, agreement).Scan(&rev); e != nil {
			return nil, e
		}
		var n int
		if e = tx.QueryRow(r.Context(), `SELECT COALESCE(max(revision_no),0)+1 FROM public.submissions WHERE obligation_id=$1`, oid).Scan(&n); e != nil {
			return nil, e
		}
		var sid string
		if e = tx.QueryRow(r.Context(), `INSERT INTO public.submissions(agreement_id,obligation_id,author_id,revision_no,note) VALUES($1,$2,$3,$4,$5) RETURNING id::text`, agreement, oid, p.UserID, n, in.Note).Scan(&sid); e != nil {
			return nil, e
		}
		for _, eid := range in.EvidenceIDs {
			tag, e := tx.Exec(r.Context(), `UPDATE public.evidence SET submission_id=$1 WHERE id=$2 AND agreement_id=$3 AND obligation_id=$4 AND uploaded_by=$5 AND submission_id IS NULL`, sid, eid, agreement, oid, p.UserID)
			if e != nil {
				return nil, e
			}
			if tag.RowsAffected() != 1 {
				return nil, invalid("Evidence is unavailable or already attached.")
			}
		}
		if _, e = tx.Exec(r.Context(), `UPDATE public.obligations SET state='SUBMITTED' WHERE id=$1`, oid); e != nil {
			return nil, e
		}
		if _, e = tx.Exec(r.Context(), `UPDATE public.agreements SET revision=revision+1,updated_at=now() WHERE id=$1`, agreement); e != nil {
			return nil, e
		}
		if e = s.event(r, tx, agreement, p.UserID, "submission.created", "submission", sid); e != nil {
			return nil, e
		}
		result = map[string]any{"id": sid, "obligation_id": oid, "revision_no": n, "submitted_at": time.Now().UTC()}
		return result, nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 201, result)
}
func (s *Server) reviewSubmission(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	sid := r.PathValue("id")
	if !validID(sid) {
		s.fail(w, r, inaccessible())
		return
	}
	var in struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	if err = decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Decision = strings.ToUpper(in.Decision)
	in.Reason = strings.TrimSpace(in.Reason)
	if (in.Decision != "ACCEPTED" && in.Decision != "REVISION_REQUESTED") || len(in.Reason) > 4000 || (in.Decision == "REVISION_REQUESTED" && in.Reason == "") {
		s.fail(w, r, invalid("Choose accept or provide a revision reason."))
		return
	}
	var result map[string]any
	_, err = s.transactWrite(r, p.UserID, "submission.review:"+sid, in, func(tx pgx.Tx) (any, error) {
		var aid, oid, author, state string
		var decision *string
		var agreementState string
		e := tx.QueryRow(r.Context(), `SELECT s.agreement_id::text,s.obligation_id::text,s.author_id::text,o.state,s.decision,a.state FROM public.submissions s JOIN public.obligations o ON o.id=s.obligation_id JOIN public.agreements a ON a.id=s.agreement_id WHERE s.id=$1 FOR UPDATE OF s,o,a`, sid).Scan(&aid, &oid, &author, &state, &decision, &agreementState)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil, inaccessible()
		}
		if e != nil {
			return nil, e
		}
		party, e := member(r.Context(), tx, aid, p.UserID)
		if e != nil {
			return nil, e
		}
		if party != "CLIENT" || author == p.UserID {
			return nil, apiFailure{403, "forbidden", "Only the client can review provider work."}
		}
		if agreementState != "ACTIVE" {
			return nil, conflict("Only active agreements accept reviews.")
		}
		if state != "SUBMITTED" || decision != nil {
			return nil, conflict("Submission is no longer awaiting review.")
		}
		tag, e := tx.Exec(r.Context(), `UPDATE public.submissions SET decision=$2,reviewed_by=$3,reviewed_at=now(),reason=$4 WHERE id=$1 AND decision IS NULL`, sid, in.Decision, p.UserID, in.Reason)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() != 1 {
			return nil, conflict("Submission was already reviewed.")
		}
		next := "ACCEPTED"
		if in.Decision == "REVISION_REQUESTED" {
			next = "REVISION_REQUESTED"
		}
		if _, e = tx.Exec(r.Context(), `UPDATE public.obligations SET state=$2,accepted_at=CASE WHEN $2='ACCEPTED' THEN now() ELSE NULL END WHERE id=$1`, oid, next); e != nil {
			return nil, e
		}
		if _, e = tx.Exec(r.Context(), `UPDATE public.agreements SET revision=revision+1,updated_at=now() WHERE id=$1`, aid); e != nil {
			return nil, e
		}
		if e = s.event(r, tx, aid, p.UserID, "submission.reviewed", "submission", sid); e != nil {
			return nil, e
		}
		result = map[string]any{"id": sid, "decision": in.Decision, "obligation_state": next}
		return result, nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, result)
}

func (s *Server) uploadEvidence(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	oid := r.PathValue("id")
	if !validID(oid) {
		s.fail(w, r, inaccessible())
		return
	}
	if s.objectStore == nil {
		s.fail(w, r, apiFailure{503, "storage_unavailable", "Private evidence storage is unavailable."})
		return
	}
	if err = r.ParseMultipartForm(storage.MaxUploadBytes + 1<<20); err != nil {
		s.fail(w, r, invalid("Upload could not be parsed or exceeds the size limit."))
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()
	file, header, err := r.FormFile("file")
	if err != nil {
		s.fail(w, r, invalid("A file is required."))
		return
	}
	defer file.Close()
	media := header.Header.Get("Content-Type")
	if media == "" {
		media = mime.TypeByExtension(strings.ToLower(filepath.Ext(header.Filename)))
	}
	media = strings.TrimSpace(media)
	if header.Size > storage.MaxUploadBytes {
		s.fail(w, r, invalid("File exceeds 10 MiB."))
		return
	}
	var agreement, party string
	var agreementState string
	err = s.transact(r, p.UserID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT o.agreement_id::text,m.party,a.state FROM public.obligations o JOIN public.memberships m ON m.agreement_id=o.agreement_id AND m.user_id=$2 JOIN public.agreements a ON a.id=o.agreement_id WHERE o.id=$1`, oid, p.UserID).Scan(&agreement, &party, &agreementState)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		s.fail(w, r, inaccessible())
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if party != "PROVIDER" {
		s.fail(w, r, apiFailure{403, "forbidden", "Only the provider can upload obligation evidence."})
		return
	}
	if agreementState != "ACTIVE" {
		s.fail(w, r, conflict("Only active agreements accept evidence uploads."))
		return
	}
	var objectID string
	if err = s.pool.QueryRow(r.Context(), `SELECT gen_random_uuid()::text`).Scan(&objectID); err != nil {
		s.fail(w, r, err)
		return
	}
	upload, err := (storage.AuthorizedUploader{Store: s.objectStore, Membership: authorization.PostgresRepository{Pool: s.pool}}).Upload(r.Context(), p.UserID, agreement, objectID, header.Filename, media, header.Size, file)
	if err != nil {
		s.fail(w, r, invalid("File type, content, size or agreement access is invalid."))
		return
	}
	digest, _ := hex.DecodeString(upload.SHA256)
	response, err := s.transactWrite(r, p.UserID, "evidence.upload:"+agreement+":"+oid, map[string]any{"obligation_id": oid, "filename": upload.OriginalFilename, "media_type": upload.MediaType, "size_bytes": upload.SizeBytes, "sha256": upload.SHA256}, func(tx pgx.Tx) (any, error) {
		var currentParty string
		var e error
		currentParty, e = member(r.Context(), tx, agreement, p.UserID)
		if e != nil {
			return nil, e
		}
		if currentParty != "PROVIDER" {
			return nil, apiFailure{403, "forbidden", "Only the provider can upload obligation evidence."}
		}
		var currentState string
		if e = tx.QueryRow(r.Context(), `SELECT state FROM public.agreements WHERE id=$1 FOR UPDATE`, agreement).Scan(&currentState); e != nil {
			return nil, e
		}
		if currentState != "ACTIVE" {
			return nil, conflict("Only active agreements accept evidence uploads.")
		}
		if e = tx.QueryRow(r.Context(), `INSERT INTO public.evidence(id,agreement_id,obligation_id,private_object_key,original_filename,sha256,size_bytes,media_type,uploaded_by) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id::text`, objectID, agreement, oid, upload.ObjectKey, upload.OriginalFilename, digest, upload.SizeBytes, upload.MediaType, p.UserID).Scan(&objectID); e != nil {
			return nil, e
		}
		if e = s.event(r, tx, agreement, p.UserID, "evidence.uploaded", "evidence", objectID); e != nil {
			return nil, e
		}
		return map[string]any{"id": objectID, "filename": upload.OriginalFilename, "media_type": upload.MediaType, "size_bytes": upload.SizeBytes, "sha256": upload.SHA256}, nil
	})
	if err != nil {
		if deleter, ok := s.objectStore.(storage.ObjectDeleter); ok {
			cleanupCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			_ = deleter.Delete(cleanupCtx, upload.ObjectKey)
			cancel()
		}
		s.fail(w, r, err)
		return
	}
	var created struct {
		ID string `json:"id"`
	}
	if err = json.Unmarshal(response, &created); err != nil {
		s.fail(w, r, err)
		return
	}
	if created.ID != objectID {
		if deleter, ok := s.objectStore.(storage.ObjectDeleter); ok {
			cleanupCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			_ = deleter.Delete(cleanupCtx, upload.ObjectKey)
			cancel()
		}
	}
	writeJSON(w, 201, response)
}
func (s *Server) downloadEvidence(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id := r.PathValue("id")
	if !validID(id) {
		s.fail(w, r, inaccessible())
		return
	}
	var agreement, key string
	err = s.transact(r, p.UserID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT agreement_id::text,private_object_key FROM public.evidence WHERE id=$1`, id).Scan(&agreement, &key)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		s.fail(w, r, inaccessible())
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	url, err := (storage.AuthorizedDownloader{Store: s.objectStore, Membership: authorization.PostgresRepository{Pool: s.pool}}).DownloadURL(r.Context(), p.UserID, agreement, key)
	if err != nil {
		if strings.Contains(err.Error(), "membership") {
			s.fail(w, r, inaccessible())
		} else {
			s.fail(w, r, apiFailure{503, "storage_unavailable", "Private evidence download is unavailable."})
		}
		return
	}
	writeJSON(w, 200, map[string]any{"url": url, "expires_in_seconds": 60})
}

func (s *Server) reportPayment(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	oid := r.PathValue("id")
	if !validID(oid) {
		s.fail(w, r, inaccessible())
		return
	}
	var in struct {
		Amount    int64  `json:"amount_minor"`
		Currency  string `json:"currency"`
		Reference string `json:"reference"`
	}
	if err = decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Amount < 1 || in.Amount > 9007199254740991 || len(in.Reference) > 500 || in.Currency != "INR" {
		s.fail(w, r, invalid("Payment amount, currency or reference is invalid."))
		return
	}
	var out map[string]any
	_, err = s.transactWrite(r, p.UserID, "payment.report:"+oid, in, func(tx pgx.Tx) (any, error) {
		var aid, state, party, currency, agreementState string
		var cap int64
		e := tx.QueryRow(r.Context(), `SELECT o.agreement_id::text,o.state,m.party,t.amount_minor,t.currency,a.state FROM public.obligations o JOIN public.terms t ON t.id=o.term_id JOIN public.memberships m ON m.agreement_id=o.agreement_id AND m.user_id=$2 JOIN public.agreements a ON a.id=o.agreement_id WHERE o.id=$1 FOR UPDATE OF o,a`, oid, p.UserID).Scan(&aid, &state, &party, &cap, &currency, &agreementState)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil, inaccessible()
		}
		if e != nil {
			return nil, e
		}
		if party != "CLIENT" {
			return nil, apiFailure{403, "forbidden", "Only the client can report a payment."}
		}
		if agreementState != "ACTIVE" {
			return nil, conflict("Payments can be reported only on active agreements.")
		}
		if state != "ACCEPTED" {
			return nil, conflict("Payment requires an accepted obligation.")
		}
		if currency != in.Currency {
			return nil, invalid("Payment currency must match the approved obligation.")
		}
		var sum int64
		if e = tx.QueryRow(r.Context(), `SELECT COALESCE(sum(amount_minor),0) FROM public.payments WHERE obligation_id=$1 AND state='CONFIRMED'`, oid).Scan(&sum); e != nil {
			return nil, e
		}
		if sum > cap || in.Amount > cap-sum {
			return nil, invalid("Payment exceeds the remaining approved amount.")
		}
		var id string
		if e = tx.QueryRow(r.Context(), `INSERT INTO public.payments(agreement_id,obligation_id,reported_by,amount_minor,currency,reference) VALUES($1,$2,$3,$4,$5,$6) RETURNING id::text`, aid, oid, p.UserID, in.Amount, in.Currency, in.Reference).Scan(&id); e != nil {
			return nil, e
		}
		if e = s.event(r, tx, aid, p.UserID, "payment.reported", "payment", id); e != nil {
			return nil, e
		}
		out = map[string]any{"id": id, "obligation_id": oid, "amount_minor": in.Amount, "currency": in.Currency, "state": "REPORTED"}
		return out, nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 201, out)
}
func (s *Server) confirmPayment(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id := r.PathValue("id")
	if !validID(id) {
		s.fail(w, r, inaccessible())
		return
	}
	var in struct {
		Decision string `json:"decision"`
	}
	if err = decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Decision = strings.ToUpper(in.Decision)
	if in.Decision != "CONFIRM" && in.Decision != "DISPUTE" {
		s.fail(w, r, invalid("Decision must be CONFIRM or DISPUTE."))
		return
	}
	response, err := s.transactWrite(r, p.UserID, "payment.confirm:"+id, in, func(tx pgx.Tx) (any, error) {
		var aid, oid, state, party string
		e := tx.QueryRow(r.Context(), `SELECT p.agreement_id::text,p.obligation_id::text,p.state,m.party FROM public.payments p JOIN public.memberships m ON m.agreement_id=p.agreement_id AND m.user_id=$2 WHERE p.id=$1 FOR UPDATE OF p`, id, p.UserID).Scan(&aid, &oid, &state, &party)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil, inaccessible()
		}
		if e != nil {
			return nil, e
		}
		if party != "PROVIDER" {
			return nil, apiFailure{403, "forbidden", "Only the provider can confirm or dispute a payment."}
		}
		if state != "REPORTED" {
			return nil, conflict("Payment is no longer awaiting confirmation.")
		}
		var amount, cap, confirmed int64
		if e = tx.QueryRow(r.Context(), `SELECT p.amount_minor,t.amount_minor FROM public.payments p JOIN public.obligations o ON o.id=p.obligation_id JOIN public.terms t ON t.id=o.term_id WHERE p.id=$1 FOR UPDATE OF o`, id).Scan(&amount, &cap); e != nil {
			return nil, e
		}
		// Lock the agreement after the obligation, as in other obligation writes.
		// Closure uses this same agreement lock before checking settlement.
		a, e := locked(r.Context(), tx, aid, p.UserID)
		if e != nil {
			return nil, e
		}
		if a.State != "ACTIVE" {
			return nil, conflict("Payments can be confirmed or disputed only on active agreements.")
		}
		if e = tx.QueryRow(r.Context(), `SELECT COALESCE(sum(amount_minor),0) FROM public.payments WHERE obligation_id=$1 AND state='CONFIRMED'`, oid).Scan(&confirmed); e != nil {
			return nil, e
		}
		if confirmed > cap || amount > cap-confirmed {
			return nil, conflict("Confirmed payments would exceed the obligation amount.")
		}
		next := "CONFIRMED"
		actorCol := "confirmed_by"
		timeCol := "confirmed_at"
		action := "payment.confirmed"
		if in.Decision == "DISPUTE" {
			next = "DISPUTED"
			actorCol = "disputed_by"
			timeCol = "disputed_at"
			action = "payment.disputed"
		}
		q := fmt.Sprintf(`UPDATE public.payments SET state=$2,%s=$3,%s=now() WHERE id=$1 AND state='REPORTED'`, actorCol, timeCol)
		tag, e := tx.Exec(r.Context(), q, id, next, p.UserID)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() != 1 {
			return nil, conflict("Payment changed concurrently.")
		}
		if e = s.event(r, tx, aid, p.UserID, action, "payment", id); e != nil {
			return nil, e
		}
		return map[string]any{"id": id, "state": next}, nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, response)
}

func (s *Server) createCorrection(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	original := r.PathValue("id")
	if !validID(original) {
		s.fail(w, r, inaccessible())
		return
	}
	var in struct {
		Amount    int64  `json:"amount_minor"`
		Currency  string `json:"currency"`
		Reference string `json:"reference"`
	}
	if err = decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Amount < 1 || in.Amount > 9007199254740991 || in.Currency != "INR" || len(in.Reference) > 500 {
		s.fail(w, r, invalid("Correction amount, currency or reference is invalid."))
		return
	}
	response, err := s.transactWrite(r, p.UserID, "payment.correction:"+original, in, func(tx pgx.Tx) (any, error) {
		var aid, oid, state, party string
		e := tx.QueryRow(r.Context(), `SELECT p.agreement_id::text,p.obligation_id::text,p.state,m.party FROM public.payments p JOIN public.memberships m ON m.agreement_id=p.agreement_id AND m.user_id=$2 WHERE p.id=$1 FOR UPDATE OF p`, original, p.UserID).Scan(&aid, &oid, &state, &party)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil, inaccessible()
		}
		if e != nil {
			return nil, e
		}
		if state != "DISPUTED" {
			return nil, conflict("Only disputed payments can be corrected.")
		}
		// Serialize the eligibility check and insertion with bilateral closure.
		a, e := locked(r.Context(), tx, aid, p.UserID)
		if e != nil {
			return nil, e
		}
		if a.State != "ACTIVE" {
			return nil, conflict("Payment corrections require an active agreement.")
		}
		var currency string
		if e = tx.QueryRow(r.Context(), `SELECT t.currency FROM public.obligations o JOIN public.terms t ON t.id=o.term_id WHERE o.id=$1`, oid).Scan(&currency); e != nil {
			return nil, e
		}
		if in.Currency != currency {
			return nil, invalid("Correction currency must match the approved obligation.")
		}
		var id string
		if e = tx.QueryRow(r.Context(), `SELECT gen_random_uuid()::text`).Scan(&id); e != nil {
			return nil, e
		}
		requestHash, _, e := canonical.Hash(mustJSON(struct {
			ReplacementID string `json:"replacement_id"`
			OriginalID    string `json:"original_id"`
			ObligationID  string `json:"obligation_id"`
			Amount        int64  `json:"amount_minor"`
			Currency      string `json:"currency"`
			Reference     string `json:"reference"`
		}{id, original, oid, in.Amount, in.Currency, in.Reference}))
		if e != nil {
			return nil, e
		}
		e = tx.QueryRow(r.Context(), `INSERT INTO public.payments(id,agreement_id,obligation_id,reported_by,amount_minor,currency,reference,state,replacement_of_payment_id,correction_request_hash) VALUES($1,$2,$3,$4,$5,$6,$7,'PENDING_CORRECTION_APPROVAL',$8,$9) RETURNING id::text`, id, aid, oid, p.UserID, in.Amount, in.Currency, in.Reference, original, requestHash[:]).Scan(&id)
		if e != nil {
			return nil, e
		}
		if e = s.event(r, tx, aid, p.UserID, "payment.correction_proposed", "payment", id); e != nil {
			return nil, e
		}
		return map[string]any{"id": id, "state": "PENDING_CORRECTION_APPROVAL", "content_hash": hex.EncodeToString(requestHash[:])}, nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 201, response)
}
func mustJSON(v any) []byte { b, _ := json.Marshal(v); return b }
func (s *Server) approveCorrection(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id := r.PathValue("id")
	if !validID(id) {
		s.fail(w, r, inaccessible())
		return
	}
	var in struct {
		ContentHash string `json:"content_hash"`
	}
	if err = decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	provided, e := hex.DecodeString(in.ContentHash)
	if e != nil || len(provided) != 32 {
		s.fail(w, r, invalid("Correction hash is invalid."))
		return
	}
	response, err := s.transactWrite(r, p.UserID, "payment.correction.approve:"+id, in, func(tx pgx.Tx) (any, error) {
		var aid, state string
		var expected []byte
		e := tx.QueryRow(r.Context(), `SELECT p.agreement_id::text,p.state,p.correction_request_hash FROM public.payments p JOIN public.memberships m ON m.agreement_id=p.agreement_id AND m.user_id=$2 WHERE p.id=$1 FOR UPDATE OF p`, id, p.UserID).Scan(&aid, &state, &expected)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil, inaccessible()
		}
		if e != nil {
			return nil, e
		}
		if state != "PENDING_CORRECTION_APPROVAL" || !equalBytes(expected, provided) {
			return nil, conflict("Correction changed or is no longer open.")
		}
		a, e := locked(r.Context(), tx, aid, p.UserID)
		if e != nil {
			return nil, e
		}
		if a.State != "ACTIVE" {
			return nil, conflict("Payment correction approvals require an active agreement.")
		}
		var alreadyApproved bool
		if e = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM public.correction_approvals WHERE payment_id=$1 AND user_id=$2)`, id, p.UserID).Scan(&alreadyApproved); e != nil {
			return nil, e
		}
		if alreadyApproved {
			return nil, conflict("This party has already approved the correction.")
		}
		if _, e = tx.Exec(r.Context(), `INSERT INTO public.correction_approvals(agreement_id,payment_id,user_id,request_hash) VALUES($1,$2,$3,$4)`, aid, id, p.UserID, provided); e != nil {
			return nil, e
		}
		var count int
		e = tx.QueryRow(r.Context(), `SELECT count(DISTINCT m.party) FROM public.correction_approvals c JOIN public.memberships m ON m.agreement_id=c.agreement_id AND m.user_id=c.user_id WHERE c.payment_id=$1 AND c.request_hash=$2`, id, provided).Scan(&count)
		if e != nil {
			return nil, e
		}
		if count == 2 {
			if _, e = tx.Exec(r.Context(), `UPDATE public.payments SET state='REPORTED' WHERE id=$1`, id); e != nil {
				return nil, e
			}
		}
		if e = s.event(r, tx, aid, p.UserID, "payment.correction_approved", "payment", id); e != nil {
			return nil, e
		}
		return map[string]any{"id": id, "approved_parties": count, "state": map[bool]string{true: "REPORTED", false: "PENDING_CORRECTION_APPROVAL"}[count == 2]}, nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, response)
}
func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (s *Server) createAmendment(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	aid := r.PathValue("id")
	if !validID(aid) {
		s.fail(w, r, inaccessible())
		return
	}
	var in struct {
		ExpectedRevision int64       `json:"expected_revision"`
		Terms            []termInput `json:"terms"`
	}
	if err = decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err = validateTerms(in.Terms); err != nil {
		s.fail(w, r, err)
		return
	}
	var out map[string]any
	_, err = s.transactWrite(r, p.UserID, "amendment.create:"+aid, in, func(tx pgx.Tx) (any, error) {
		a, e := locked(r.Context(), tx, aid, p.UserID)
		if e != nil {
			return nil, e
		}
		if a.State != "ACTIVE" || a.ActiveVersionID == nil {
			return nil, conflict("Only an active agreement can be amended.")
		}
		if a.Revision != in.ExpectedRevision {
			return nil, conflict("Agreement changed. Refresh and retry.")
		}
		var openAmendment bool
		if e = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM public.versions WHERE agreement_id=$1 AND change_type='AMENDMENT' AND state IN ('DRAFT','PROPOSED'))`, aid).Scan(&openAmendment); e != nil {
			return nil, e
		}
		if openAmendment {
			return nil, conflict("An amendment is already open.")
		}
		var client, provider string
		rows, e := tx.Query(r.Context(), `SELECT user_id::text,party FROM public.memberships WHERE agreement_id=$1`, aid)
		if e != nil {
			return nil, e
		}
		for rows.Next() {
			var uid, party string
			if e = rows.Scan(&uid, &party); e != nil {
				rows.Close()
				return nil, e
			}
			if party == "CLIENT" {
				client = uid
			} else {
				provider = uid
			}
		}
		rows.Close()
		var num int
		if e = tx.QueryRow(r.Context(), `SELECT COALESCE(max(version_no),0)+1 FROM public.versions WHERE agreement_id=$1`, aid).Scan(&num); e != nil {
			return nil, e
		}
		var vid string
		if e = tx.QueryRow(r.Context(), `INSERT INTO public.versions(agreement_id,version_no,parent_id,change_type,author_id) VALUES($1,$2,$3,'AMENDMENT',$4) RETURNING id::text`, aid, num, a.ActiveVersionID, p.UserID).Scan(&vid); e != nil {
			return nil, e
		}
		if e = replaceTerms(r.Context(), tx, aid, vid, in.Terms); e != nil {
			return nil, e
		}
		body, hash, e := canonicalContent(aid, client, provider, in.Terms)
		if e != nil {
			return nil, e
		}
		if _, e = tx.Exec(r.Context(), `UPDATE public.versions SET state='PROPOSED',canonical_json=$2::jsonb,content_hash=$3,proposed_at=now() WHERE id=$1`, vid, body, hash[:]); e != nil {
			return nil, e
		}
		if _, e = tx.Exec(r.Context(), `UPDATE public.agreements SET revision=revision+1,updated_at=now() WHERE id=$1`, aid); e != nil {
			return nil, e
		}
		if e = s.event(r, tx, aid, p.UserID, "amendment.proposed", "version", vid); e != nil {
			return nil, e
		}
		out = map[string]any{"id": vid, "version_no": num, "content_hash": hex.EncodeToString(hash[:]), "state": "PROPOSED"}
		return out, nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 201, out)
}
func (s *Server) approveAmendment(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	vid := r.PathValue("id")
	if !validID(vid) {
		s.fail(w, r, inaccessible())
		return
	}
	var in struct {
		ContentHash      string `json:"content_hash"`
		ExpectedRevision int64  `json:"expected_revision"`
	}
	if err = decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	provided, e := hex.DecodeString(in.ContentHash)
	if e != nil || len(provided) != 32 {
		s.fail(w, r, invalid("Amendment hash is invalid."))
		return
	}
	var out map[string]any
	_, err = s.transactWrite(r, p.UserID, "amendment.approve:"+vid, in, func(tx pgx.Tx) (any, error) {
		var aid, parent, state string
		var stored, raw []byte
		e := tx.QueryRow(r.Context(), `SELECT agreement_id::text,parent_id::text,state,content_hash,canonical_json FROM public.versions WHERE id=$1 AND change_type='AMENDMENT' FOR UPDATE`, vid).Scan(&aid, &parent, &state, &stored, &raw)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil, inaccessible()
		}
		if e != nil {
			return nil, e
		}
		a, e := locked(r.Context(), tx, aid, p.UserID)
		if e != nil {
			return nil, e
		}
		if a.State != "ACTIVE" || a.ActiveVersionID == nil || *a.ActiveVersionID != parent {
			return nil, conflict("Active amendment baseline changed.")
		}
		if a.Revision != in.ExpectedRevision {
			return nil, conflict("Agreement changed. Refresh and retry.")
		}
		if state != "PROPOSED" {
			return nil, conflict("Amendment is no longer awaiting approval.")
		}
		computed, _, e := canonical.Hash(raw)
		if e != nil {
			return nil, e
		}
		if !equalBytes(computed[:], provided) || !equalBytes(stored, provided) {
			return nil, conflict("Amendment content hash changed.")
		}
		var alreadyApproved bool
		if e = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM public.approvals WHERE version_id=$1 AND user_id=$2)`, vid, p.UserID).Scan(&alreadyApproved); e != nil {
			return nil, e
		}
		if alreadyApproved {
			return nil, conflict("This party has already approved the amendment.")
		}
		if _, e = tx.Exec(r.Context(), `INSERT INTO public.approvals(agreement_id,version_id,user_id,content_hash) VALUES($1,$2,$3,$4)`, aid, vid, p.UserID, stored); e != nil {
			return nil, e
		}
		var n int
		if e = tx.QueryRow(r.Context(), `SELECT count(*) FROM public.approvals WHERE version_id=$1 AND content_hash=$2`, vid, stored).Scan(&n); e != nil {
			return nil, e
		}
		if n == 2 {
			if e = s.reconcileAmendment(r, tx, aid, parent, vid); e != nil {
				return nil, e
			}
			if _, e = tx.Exec(r.Context(), `UPDATE public.versions SET state='SUPERSEDED' WHERE id=$1`, parent); e != nil {
				return nil, e
			}
			if _, e = tx.Exec(r.Context(), `UPDATE public.versions SET state='ACTIVE' WHERE id=$1`, vid); e != nil {
				return nil, e
			}
			if _, e = tx.Exec(r.Context(), `UPDATE public.agreements SET active_version_id=$2,revision=revision+1,updated_at=now() WHERE id=$1`, aid, vid); e != nil {
				return nil, e
			}
		} else {
			if _, e = tx.Exec(r.Context(), `UPDATE public.agreements SET revision=revision+1,updated_at=now() WHERE id=$1`, aid); e != nil {
				return nil, e
			}
		}
		if e = s.event(r, tx, aid, p.UserID, "amendment.approved", "version", vid); e != nil {
			return nil, e
		}
		out = map[string]any{"id": vid, "approved_parties": n, "active": n == 2}
		return out, nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, out)
}
func (s *Server) reconcileAmendment(r *http.Request, tx pgx.Tx, aid, parent, vid string) error {
	// Existing activity and payment history pins an obligation to its original term.
	var changedWithHistory bool
	err := tx.QueryRow(r.Context(), `SELECT EXISTS(
	 SELECT 1 FROM public.obligations o JOIN public.terms oldt ON oldt.agreement_id=o.agreement_id AND oldt.id=o.term_id
	 JOIN public.terms nextt ON nextt.version_id=$2 AND nextt.stable_term_key=o.stable_term_key
	 WHERE o.agreement_id=$1 AND o.state<>'SUPERSEDED'
	 AND ROW(oldt.description,oldt.acceptance_criteria,oldt.due_at,oldt.review_days,oldt.payment_due_days,oldt.amount_minor,oldt.currency)
	     IS DISTINCT FROM ROW(nextt.description,nextt.acceptance_criteria,nextt.due_at,nextt.review_days,nextt.payment_due_days,nextt.amount_minor,nextt.currency)
	 AND (o.state<>'PENDING' OR EXISTS(SELECT 1 FROM public.submissions s WHERE s.obligation_id=o.id) OR EXISTS(SELECT 1 FROM public.evidence e WHERE e.agreement_id=o.agreement_id AND e.obligation_id=o.id) OR EXISTS(SELECT 1 FROM public.payments p WHERE p.obligation_id=o.id))
	)`, aid, vid).Scan(&changedWithHistory)
	if err != nil {
		return err
	}
	if changedWithHistory {
		return conflict("Commitments with submission, evidence, payment or completion history must remain unchanged; add other work as a new commitment.")
	}
	rows, err := tx.Query(r.Context(), `SELECT o.id::text,o.stable_term_key FROM public.obligations o WHERE o.agreement_id=$1 AND o.state='PENDING' AND NOT EXISTS(SELECT 1 FROM public.submissions s WHERE s.obligation_id=o.id) AND NOT EXISTS(SELECT 1 FROM public.evidence e WHERE e.agreement_id=o.agreement_id AND e.obligation_id=o.id) AND NOT EXISTS(SELECT 1 FROM public.payments p WHERE p.obligation_id=o.id)`, aid)
	if err != nil {
		return err
	}
	eligible := map[string]string{}
	for rows.Next() {
		var id, key string
		if err = rows.Scan(&id, &key); err != nil {
			rows.Close()
			return err
		}
		eligible[id] = key
	}
	rows.Close()
	for id, key := range eligible {
		var termID string
		e := tx.QueryRow(r.Context(), `SELECT id::text FROM public.terms WHERE version_id=$1 AND stable_term_key=$2`, vid, key).Scan(&termID)
		if errors.Is(e, pgx.ErrNoRows) {
			if _, e = tx.Exec(r.Context(), `UPDATE public.obligations SET state='SUPERSEDED' WHERE id=$1`, id); e != nil {
				return e
			}
		} else if e != nil {
			return e
		} else if _, e = tx.Exec(r.Context(), `UPDATE public.obligations SET term_id=$2 WHERE id=$1`, id, termID); e != nil {
			return e
		}
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO public.obligations(agreement_id,term_id,stable_term_key) SELECT $1,t.id,t.stable_term_key FROM public.terms t WHERE t.version_id=$2 AND NOT EXISTS(SELECT 1 FROM public.obligations o WHERE o.agreement_id=$1 AND o.stable_term_key=t.stable_term_key AND o.state<>'SUPERSEDED')`, aid, vid)
	return err
}
func (s *Server) withdrawAmendment(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	vid := r.PathValue("id")
	var out any
	_, err = s.transactWrite(r, p.UserID, "amendment.withdraw:"+vid, map[string]string{"id": vid}, func(tx pgx.Tx) (any, error) {
		var aid, author, state string
		e := tx.QueryRow(r.Context(), `SELECT agreement_id::text,author_id::text,state FROM public.versions WHERE id=$1 AND change_type='AMENDMENT' FOR UPDATE`, vid).Scan(&aid, &author, &state)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil, inaccessible()
		}
		if e != nil {
			return nil, e
		}
		a, e := locked(r.Context(), tx, aid, p.UserID)
		if e != nil {
			return nil, e
		}
		if author != p.UserID {
			return nil, apiFailure{403, "forbidden", "Only the proposer can withdraw this amendment."}
		}
		if state != "PROPOSED" {
			return nil, conflict("Amendment is no longer open.")
		}
		if a.State != "ACTIVE" {
			return nil, conflict("Amendment withdrawal requires an active agreement.")
		}
		if _, e = tx.Exec(r.Context(), `UPDATE public.versions SET state='WITHDRAWN' WHERE id=$1`, vid); e != nil {
			return nil, e
		}
		if e = s.event(r, tx, aid, p.UserID, "amendment.withdrawn", "version", vid); e != nil {
			return nil, e
		}
		out = map[string]string{"id": vid, "state": "WITHDRAWN"}
		return out, nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, out)
}

func (s *Server) voteClose(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	aid := r.PathValue("id")
	if !validID(aid) {
		s.fail(w, r, inaccessible())
		return
	}
	var in struct {
		ExpectedRevision int64 `json:"expected_revision"`
	}
	if err = decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var out map[string]any
	_, err = s.transactWrite(r, p.UserID, "agreement.close:"+aid, in, func(tx pgx.Tx) (any, error) {
		a, e := locked(r.Context(), tx, aid, p.UserID)
		if e != nil {
			return nil, e
		}
		if a.State != "ACTIVE" || a.ActiveVersionID == nil {
			return nil, conflict("Only active agreements can be closed.")
		}
		if in.ExpectedRevision != a.Revision {
			return nil, conflict("Agreement changed. Refresh and retry.")
		}
		var unsettled int
		e = tx.QueryRow(r.Context(), `SELECT (SELECT count(*) FROM public.obligations WHERE agreement_id=$1 AND state NOT IN ('ACCEPTED','SUPERSEDED'))+(SELECT count(*) FROM public.payments p WHERE p.agreement_id=$1 AND p.state IN ('REPORTED','DISPUTED','PENDING_CORRECTION_APPROVAL') AND NOT (p.state='DISPUTED' AND EXISTS(SELECT 1 FROM public.payments replacement WHERE replacement.replacement_of_payment_id=p.id AND replacement.state='CONFIRMED')))+(SELECT count(*) FROM public.versions WHERE agreement_id=$1 AND change_type='AMENDMENT' AND state IN ('DRAFT','PROPOSED'))`, aid).Scan(&unsettled)
		if e != nil {
			return nil, e
		}
		if unsettled > 0 {
			return nil, conflict("Outstanding obligations, payments or amendments prevent closure.")
		}
		var alreadyVoted bool
		if e = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM public.closure_votes WHERE agreement_id=$1 AND version_id=$2 AND user_id=$3)`, aid, *a.ActiveVersionID, p.UserID).Scan(&alreadyVoted); e != nil {
			return nil, e
		}
		if alreadyVoted {
			return nil, conflict("You have already voted to close this agreement.")
		}
		if _, e = tx.Exec(r.Context(), `INSERT INTO public.closure_votes(agreement_id,version_id,user_id) VALUES($1,$2,$3)`, aid, *a.ActiveVersionID, p.UserID); e != nil {
			return nil, e
		}
		var n int
		e = tx.QueryRow(r.Context(), `SELECT count(*) FROM public.closure_votes WHERE agreement_id=$1 AND version_id=$2`, aid, *a.ActiveVersionID).Scan(&n)
		if e != nil {
			return nil, e
		}
		closed := n == 2
		if closed {
			if _, e = tx.Exec(r.Context(), `UPDATE public.agreements SET state='COMPLETED',revision=revision+1,updated_at=now() WHERE id=$1 AND state='ACTIVE'`, aid); e != nil {
				return nil, e
			}
		} else if _, e = tx.Exec(r.Context(), `UPDATE public.agreements SET revision=revision+1,updated_at=now() WHERE id=$1`, aid); e != nil {
			return nil, e
		}
		if e = s.event(r, tx, aid, p.UserID, "agreement.closure_voted", "agreement", aid); e != nil {
			return nil, e
		}
		if closed {
			if e = s.event(r, tx, aid, p.UserID, "agreement.closed", "agreement", aid); e != nil {
				return nil, e
			}
		}
		out = map[string]any{"state": map[bool]string{true: "COMPLETED", false: "ACTIVE"}[closed], "votes": n, "required": 2}
		return out, nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, out)
}

func (s *Server) listActivity(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	aid := r.PathValue("id")
	if !validID(aid) {
		s.fail(w, r, inaccessible())
		return
	}
	before := int64(^uint64(0) >> 1)
	if raw := r.URL.Query().Get("cursor"); raw != "" {
		before, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || before <= 0 {
			s.fail(w, r, invalid("Invalid activity cursor."))
			return
		}
	}
	type event struct {
		Sequence   int64     `json:"sequence"`
		Actor      string    `json:"actor_id"`
		Action     string    `json:"action"`
		Resource   string    `json:"resource_type"`
		ResourceID *string   `json:"resource_id"`
		At         time.Time `json:"occurred_at"`
	}
	out := make([]event, 0)
	err = s.transact(r, p.UserID, func(tx pgx.Tx) error {
		if _, e := member(r.Context(), tx, aid, p.UserID); e != nil {
			return e
		}
		rows, e := tx.Query(r.Context(), `SELECT sequence_no,actor_id::text,action,entity_type,entity_id,occurred_at FROM public.audit_events WHERE agreement_id=$1 AND sequence_no<$2 ORDER BY sequence_no DESC LIMIT 100`, aid, before)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var item event
			if e = rows.Scan(&item.Sequence, &item.Actor, &item.Action, &item.Resource, &item.ResourceID, &item.At); e != nil {
				return e
			}
			out = append(out, item)
		}
		return rows.Err()
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": out, "next_cursor": func() any {
		if len(out) == 100 {
			return strconv.FormatInt(out[len(out)-1].Sequence, 10)
		}
		return nil
	}()})
}

func (s *Server) report(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	aid := r.PathValue("id")
	if !validID(aid) {
		s.fail(w, r, inaccessible())
		return
	}
	var data any
	err = s.transact(r, p.UserID, func(tx pgx.Tx) error {
		var a agreementView
		err := tx.QueryRow(r.Context(), `SELECT a.id::text,a.title,a.currency,a.state,a.revision,a.created_by::text,a.active_version_id::text,m.party FROM public.agreements a JOIN public.memberships m ON m.agreement_id=a.id AND m.user_id=$2 WHERE a.id=$1`, aid, p.UserID).Scan(&a.ID, &a.Title, &a.Currency, &a.State, &a.Revision, &a.CreatedBy, &a.ActiveVersionID, &a.Party)
		if errors.Is(err, pgx.ErrNoRows) {
			return inaccessible()
		}
		if err != nil {
			return err
		}
		var obligations []obligationView
		rows, err := tx.Query(r.Context(), `SELECT o.id::text,v.id::text,t.stable_term_key,t.description,t.due_at,t.amount_minor,o.state,COALESCE((SELECT sum(amount_minor) FROM public.payments p WHERE p.obligation_id=o.id AND p.state='CONFIRMED'),0) FROM public.obligations o JOIN public.terms t ON t.id=o.term_id JOIN public.versions v ON v.id=t.version_id WHERE o.agreement_id=$1 ORDER BY o.created_at`, aid)
		if err != nil {
			return err
		}
		for rows.Next() {
			var o obligationView
			if err = rows.Scan(&o.ID, &o.VersionID, &o.TermKey, &o.Description, &o.DueAt, &o.AmountMinor, &o.State, &o.ConfirmedMinor); err != nil {
				rows.Close()
				return err
			}
			o.DueAt = utcDeadline(o.DueAt)
			obligations = append(obligations, o)
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return err
		}
		type participant struct {
			Party       string `json:"party"`
			DisplayName string `json:"display_name"`
		}
		type reportVersion struct {
			Number     int    `json:"version_no"`
			State      string `json:"state"`
			ChangeType string `json:"change_type"`
			Hash       string `json:"content_hash"`
		}
		type reportEvent struct {
			Sequence   int64     `json:"sequence"`
			Actor      string    `json:"actor_id"`
			Action     string    `json:"action"`
			Resource   string    `json:"resource_type"`
			ResourceID *string   `json:"resource_id"`
			At         time.Time `json:"occurred_at"`
		}
		participants := make([]participant, 0, 2)
		members, err := tx.Query(r.Context(), `SELECT party,display_name FROM public.report_participants($1) ORDER BY party`, aid)
		if err != nil {
			return err
		}
		for members.Next() {
			var item participant
			if err = members.Scan(&item.Party, &item.DisplayName); err != nil {
				members.Close()
				return err
			}
			participants = append(participants, item)
		}
		members.Close()
		if err = members.Err(); err != nil {
			return err
		}
		versions := make([]reportVersion, 0)
		vrows, err := tx.Query(r.Context(), `SELECT version_no,state,change_type,COALESCE(encode(content_hash,'hex'),'') FROM public.versions WHERE agreement_id=$1 ORDER BY version_no`, aid)
		if err != nil {
			return err
		}
		for vrows.Next() {
			var item reportVersion
			if err = vrows.Scan(&item.Number, &item.State, &item.ChangeType, &item.Hash); err != nil {
				vrows.Close()
				return err
			}
			versions = append(versions, item)
		}
		vrows.Close()
		if err = vrows.Err(); err != nil {
			return err
		}
		submissions := make([]submissionView, 0)
		srows, err := tx.Query(r.Context(), `SELECT s.id::text,s.revision_no,s.author_id::text,s.note,s.submitted_at,s.decision,COALESCE(s.reason,'') FROM public.submissions s JOIN public.obligations o ON o.id=s.obligation_id WHERE s.agreement_id=$1 ORDER BY s.submitted_at,s.id`, aid)
		if err != nil {
			return err
		}
		for srows.Next() {
			var item submissionView
			if err = srows.Scan(&item.ID, &item.Revision, &item.AuthorID, &item.Note, &item.SubmittedAt, &item.Decision, &item.Reason); err != nil {
				srows.Close()
				return err
			}
			submissions = append(submissions, item)
		}
		srows.Close()
		if err = srows.Err(); err != nil {
			return err
		}
		for i := range submissions {
			submissions[i].Evidence = make([]evidenceView, 0)
			erows, ee := tx.Query(r.Context(), `SELECT id::text,original_filename,media_type,size_bytes,uploaded_at FROM public.evidence WHERE submission_id=$1 ORDER BY uploaded_at,id`, submissions[i].ID)
			if ee != nil {
				return ee
			}
			for erows.Next() {
				var file evidenceView
				if ee = erows.Scan(&file.ID, &file.Filename, &file.MediaType, &file.Size, &file.UploadedAt); ee != nil {
					erows.Close()
					return ee
				}
				submissions[i].Evidence = append(submissions[i].Evidence, file)
			}
			if ee = erows.Err(); ee != nil {
				erows.Close()
				return ee
			}
			erows.Close()
		}
		payments := make([]paymentView, 0)
		prows, err := tx.Query(r.Context(), `SELECT id::text,amount_minor,currency,reference,state,replacement_of_payment_id::text,created_at,NULL FROM public.payments WHERE agreement_id=$1 ORDER BY created_at,id`, aid)
		if err != nil {
			return err
		}
		for prows.Next() {
			var item paymentView
			if err = prows.Scan(&item.ID, &item.Amount, &item.Currency, &item.Reference, &item.State, &item.ReplacementOf, &item.CreatedAt, &item.CorrectionHash); err != nil {
				prows.Close()
				return err
			}
			payments = append(payments, item)
		}
		prows.Close()
		if err = prows.Err(); err != nil {
			return err
		}
		var closureVotes int
		if a.ActiveVersionID != nil {
			_ = tx.QueryRow(r.Context(), `SELECT count(*) FROM public.closure_votes WHERE agreement_id=$1 AND version_id=$2`, aid, *a.ActiveVersionID).Scan(&closureVotes)
		}
		activity := make([]reportEvent, 0)
		arows, err := tx.Query(r.Context(), `SELECT sequence_no,actor_id::text,action,entity_type,entity_id,occurred_at FROM public.audit_events WHERE agreement_id=$1 ORDER BY sequence_no DESC LIMIT 100`, aid)
		if err != nil {
			return err
		}
		for arows.Next() {
			var item reportEvent
			if err = arows.Scan(&item.Sequence, &item.Actor, &item.Action, &item.Resource, &item.ResourceID, &item.At); err != nil {
				arows.Close()
				return err
			}
			activity = append(activity, item)
		}
		arows.Close()
		if err = arows.Err(); err != nil {
			return err
		}
		var hash string
		if a.ActiveVersionID != nil {
			_ = tx.QueryRow(r.Context(), `SELECT encode(content_hash,'hex') FROM public.versions WHERE id=$1`, *a.ActiveVersionID).Scan(&hash)
		}
		data = struct {
			Agreement    agreementView
			Hash         string
			Participants []participant
			Obligations  []obligationView
			Submissions  []submissionView
			Payments     []paymentView
			Versions     []reportVersion
			ClosureVotes int
			Activity     []reportEvent
			Generated    time.Time
		}{a, hash, participants, obligations, submissions, payments, versions, closureVotes, activity, time.Now().UTC()}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	disposition := "inline"
	if r.URL.Query().Get("download") == "1" {
		disposition = "attachment"
	}
	w.Header().Set("Content-Disposition", disposition+`; filename="promiseledger-report.html"`)
	_ = reportTemplate.Execute(w, data)
}

var reportTemplate = template.Must(template.New("report").Funcs(template.FuncMap{"money": func(amount int64) string { return fmt.Sprintf("%d.%02d", amount/100, amount%100) }}).Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>{{.Agreement.Title}} — PromiseLedger report</title><style>body{font:16px/1.5 system-ui,sans-serif;max-width:900px;margin:2rem auto;padding:0 1rem;color:#182621}header{border-bottom:2px solid #247a5a;padding-bottom:1rem}h1{font-size:2rem}.meta{color:#42544c}table{width:100%;border-collapse:collapse}th,td{text-align:left;border-bottom:1px solid #ccd6d1;padding:.6rem;vertical-align:top}section{break-inside:avoid;margin:2rem 0}@media print{button{display:none}body{margin:0;max-width:none}}</style><header><h1>{{.Agreement.Title}}</h1><p>Agreement {{.Agreement.ID}} · {{.Agreement.State}} · {{.Agreement.Currency}}</p><p class="meta">Active version hash: {{.Hash}}</p><p>Generated {{.Generated.Format "2006-01-02 15:04 UTC"}}</p></header><section><h2>Participants</h2><ul>{{range .Participants}}<li>{{.Party}} — {{if .DisplayName}}{{.DisplayName}}{{else}}Unnamed participant{{end}}</li>{{end}}</ul></section><section><h2>Version history</h2><ul>{{range .Versions}}<li>Version {{.Number}} · {{.ChangeType}} · {{.State}} · {{.Hash}}</li>{{end}}</ul></section><section><h2>Obligations</h2><table><thead><tr><th>Commitment</th><th>Status</th><th>Due</th><th>Approved amount</th><th>Confirmed</th></tr></thead><tbody>{{range .Obligations}}<tr><td>{{.TermKey}} — {{.Description}}</td><td>{{.State}}</td><td>{{if .DueAt}}{{.DueAt.Format "2006-01-02"}}{{else}}No deadline{{end}}</td><td>{{money .AmountMinor}} {{$.Agreement.Currency}}</td><td>{{money .ConfirmedMinor}} {{$.Agreement.Currency}}</td></tr>{{else}}<tr><td colspan="5">No obligations.</td></tr>{{end}}</tbody></table></section><section><h2>Submissions and reviews</h2><ul>{{range .Submissions}}<li>Revision {{.Revision}} · {{.AuthorID}} · {{.SubmittedAt.Format "2006-01-02 15:04 UTC"}} · {{if .Decision}}{{.Decision}}{{else}}Awaiting review{{end}} — {{.Note}}{{if .Reason}} ({{.Reason}}){{end}}<ul>{{range .Evidence}}<li>{{.Filename}} ({{.MediaType}}, {{.Size}} bytes)</li>{{end}}</ul></li>{{else}}<li>No submissions.</li>{{end}}</ul></section><section><h2>Payment reconciliation</h2><ul>{{range .Payments}}<li>{{money .Amount}} {{.Currency}} · {{.State}} · {{.Reference}}{{if .ReplacementOf}} · replacement of {{.ReplacementOf}}{{end}}</li>{{else}}<li>No payments.</li>{{end}}</ul></section><section><h2>Closure</h2><p>{{.Agreement.State}} · {{.ClosureVotes}} of 2 closure votes for the active version.</p></section><section><h2>Recent activity</h2><ol>{{range .Activity}}<li>{{.At.Format "2006-01-02 15:04 UTC"}} · {{.Actor}} · {{.Action}} · {{.Resource}}{{if .ResourceID}} {{.ResourceID}}{{end}}</li>{{else}}<li>No activity.</li>{{end}}</ol></section><button onclick="window.print()">Print or save as PDF</button></html>`))
