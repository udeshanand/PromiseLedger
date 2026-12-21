package platform

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/promiseledger/promiseledger/backend/internal/audit"
	"github.com/promiseledger/promiseledger/backend/internal/auth"
	"github.com/promiseledger/promiseledger/backend/internal/canonical"
	"github.com/promiseledger/promiseledger/backend/internal/idempotency"
)

type apiFailure struct {
	status        int
	code, message string
}

func (e apiFailure) Error() string  { return e.message }
func invalid(message string) error  { return apiFailure{422, "invalid_input", message} }
func conflict(message string) error { return apiFailure{409, "conflict", message} }
func inaccessible() error           { return apiFailure{404, "not_found", "Agreement not found."} }

type agreementView struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	Currency        string  `json:"currency"`
	State           string  `json:"state"`
	Revision        int64   `json:"revision"`
	CreatedBy       string  `json:"created_by"`
	Party           string  `json:"party"`
	ActiveVersionID *string `json:"active_version_id"`
}
type termInput struct {
	StableTermKey      string     `json:"stable_term_key"`
	Description        string     `json:"description"`
	AcceptanceCriteria []string   `json:"acceptance_criteria"`
	DueAt              *time.Time `json:"due_at"`
	ReviewDays         int        `json:"review_days"`
	PaymentDueDays     int        `json:"payment_due_days"`
	AmountMinor        int64      `json:"amount_minor"`
}
type versionInput struct {
	ParentID         *string     `json:"parent_id"`
	ExpectedRevision int64       `json:"expected_revision"`
	Terms            []termInput `json:"terms"`
}
type versionView struct {
	ID                     string      `json:"id"`
	VersionNo              int         `json:"version_no"`
	ParentID               *string     `json:"parent_id"`
	ChangeType             string      `json:"change_type"`
	State                  string      `json:"state"`
	AuthorID               string      `json:"author_id"`
	ContentHash            *string     `json:"content_hash"`
	CanonicalSchemaVersion int         `json:"canonical_schema_version"`
	Terms                  []termInput `json:"terms"`
	Approvals              []string    `json:"approvals"`
}

func (s *Server) registerAgreementRoutes(mux *http.ServeMux) {
	for _, route := range []struct {
		pattern string
		fn      http.HandlerFunc
	}{
		{"GET /api/v1/agreements", s.listAgreements}, {"POST /api/v1/agreements", s.createAgreement},
		{"GET /api/v1/agreements/{id}", s.getAgreement},
		{"POST /api/v1/agreements/{id}/invites", s.createInvite},
		{"GET /api/v1/agreements/{id}/invites", s.listInvites},
		{"DELETE /api/v1/agreements/{id}/invites/{invite_id}", s.revokeInvite},
		{"POST /api/v1/invites/redeem", s.redeemInvite},
		{"GET /api/v1/agreements/{id}/versions", s.listVersions},
		{"POST /api/v1/agreements/{id}/versions", s.createVersion},
		{"PUT /api/v1/agreements/{id}/versions/{version_id}", s.editVersion},
		{"POST /api/v1/agreements/{id}/versions/{version_id}/propose", s.proposeVersion},
		{"POST /api/v1/agreements/{id}/versions/{version_id}/approve", s.approveVersion},
	} {
		mux.Handle(route.pattern, s.verifier.Middleware(route.fn))
	}
}

func (s *Server) actor(r *http.Request) (auth.Principal, error) {
	if s.pool == nil {
		return auth.Principal{}, apiFailure{503, "not_ready", "Essential dependency unavailable."}
	}
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return auth.Principal{}, apiFailure{401, "unauthenticated", "Authentication required."}
	}
	return p, nil
}
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var e apiFailure
	if errors.As(err, &e) {
		writeError(w, r, e.status, e.code, e.message, nil)
		return
	}
	s.logger.Error("agreement request failed", "request_id", requestID(r.Context()))
	writeError(w, r, 500, "internal_error", "The request could not be completed.", nil)
}
func decode(r *http.Request, dst any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		return invalid("Invalid JSON request.")
	}
	var extra any
	if err := d.Decode(&extra); err == nil {
		return invalid("Only one JSON object is allowed.")
	} else if !errors.Is(err, io.EOF) {
		return invalid("Invalid JSON request.")
	}
	return nil
}
func validID(v string) bool {
	if len(v) != 36 {
		return false
	}
	for i, c := range v {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
		} else if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
			return false
		}
	}
	return true
}
func (s *Server) transact(r *http.Request, actorID string, fn func(pgx.Tx) error) error {
	tx, err := s.pool.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if _, err = tx.Exec(r.Context(), "SELECT set_config('app.user_id',$1,true)", actorID); err != nil {
		return err
	}
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit(r.Context())
}

// transactWrite stores the response in the same transaction as the domain write.
// Replays return that response without rerunning authorization-sensitive work.
func (s *Server) transactWrite(r *http.Request, actorID, operation string, input any, fn func(pgx.Tx) (any, error)) (json.RawMessage, error) {
	operation = strings.ToLower(operation)
	key := r.Header.Get("Idempotency-Key")
	if len(key) < 8 || len(key) > 200 || strings.TrimSpace(key) != key {
		return nil, invalid("Idempotency-Key must contain 8 to 200 characters.")
	}
	request, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	var response json.RawMessage
	err = s.transact(r, actorID, func(tx pgx.Tx) error {
		if _, e := tx.Exec(r.Context(), `INSERT INTO public.profiles(id) VALUES($1) ON CONFLICT(id) DO NOTHING`, actorID); e != nil {
			return e
		}
		result, e := idempotency.Run(r.Context(), tx, actorID, operation, key, request, func(context.Context) (json.RawMessage, error) {
			value, e := fn(tx)
			if e != nil {
				return nil, e
			}
			return json.Marshal(value)
		})
		if e != nil {
			return e
		}
		response = result.Metadata
		return nil
	})
	if errors.Is(err, idempotency.ErrConflict) {
		return nil, conflict("Idempotency-Key was reused with different input.")
	}
	return response, err
}
func (s *Server) transactReplay(r *http.Request, actorID, operation string, input any, result func() any, fn func(pgx.Tx) error) (json.RawMessage, error) {
	return s.transactWrite(r, actorID, operation, input, func(tx pgx.Tx) (any, error) {
		if err := fn(tx); err != nil {
			return nil, err
		}
		return result(), nil
	})
}
func member(ctx context.Context, tx pgx.Tx, id, user string) (string, error) {
	var party string
	err := tx.QueryRow(ctx, `SELECT party FROM public.memberships WHERE agreement_id=$1 AND user_id=$2`, id, user).Scan(&party)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", inaccessible()
	}
	return party, err
}
func locked(ctx context.Context, tx pgx.Tx, id, user string) (agreementView, error) {
	var v agreementView
	err := tx.QueryRow(ctx, `SELECT a.id::text,a.title,a.currency,a.state,a.revision,a.created_by::text,a.active_version_id::text,m.party FROM public.agreements a JOIN public.memberships m ON m.agreement_id=a.id AND m.user_id=$2 WHERE a.id=$1 FOR UPDATE OF a`, id, user).Scan(&v.ID, &v.Title, &v.Currency, &v.State, &v.Revision, &v.CreatedBy, &v.ActiveVersionID, &v.Party)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, inaccessible()
	}
	return v, err
}
func (s *Server) event(r *http.Request, tx pgx.Tx, id, actor, action, kind, entity string) error {
	_, _, err := audit.Append(r.Context(), tx, audit.Event{AgreementID: id, ActorID: actor, Action: action, EntityType: kind, EntityID: &entity, RequestID: requestID(r.Context())})
	return err
}

func (s *Server) listAgreements(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	result := make([]agreementView, 0)
	err = s.transact(r, p.UserID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT a.id::text,a.title,a.currency,a.state,a.revision,a.created_by::text,a.active_version_id::text,m.party FROM public.agreements a JOIN public.memberships m ON m.agreement_id=a.id WHERE m.user_id=$1 ORDER BY a.created_at DESC,a.id DESC LIMIT 100`, p.UserID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a agreementView
			if err = rows.Scan(&a.ID, &a.Title, &a.Currency, &a.State, &a.Revision, &a.CreatedBy, &a.ActiveVersionID, &a.Party); err != nil {
				return err
			}
			result = append(result, a)
		}
		if err = rows.Err(); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, result)
}
func (s *Server) createAgreement(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Title string `json:"title"`
		Party string `json:"party"`
	}
	if err = decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	if len(in.Title) < 1 || len(in.Title) > 200 || (in.Party != "CLIENT" && in.Party != "PROVIDER") {
		s.fail(w, r, invalid("Title and party are required."))
		return
	}
	var a agreementView
	response, err := s.transactWrite(r, p.UserID, "agreement.create", in, func(tx pgx.Tx) (any, error) {
		if _, e := tx.Exec(r.Context(), `INSERT INTO public.profiles(id) VALUES($1) ON CONFLICT(id) DO NOTHING`, p.UserID); e != nil {
			return nil, e
		}
		if e := tx.QueryRow(r.Context(), `INSERT INTO public.agreements(created_by,title) VALUES($1,$2) RETURNING id::text,currency,state,revision`, p.UserID, in.Title).Scan(&a.ID, &a.Currency, &a.State, &a.Revision); e != nil {
			return nil, e
		}
		if _, e := tx.Exec(r.Context(), `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,$3)`, a.ID, p.UserID, in.Party); e != nil {
			return nil, e
		}
		var versionID string
		if e := tx.QueryRow(r.Context(), `INSERT INTO public.versions(agreement_id,version_no,change_type,author_id) VALUES($1,1,'INITIAL',$2) RETURNING id::text`, a.ID, p.UserID).Scan(&versionID); e != nil {
			return nil, e
		}
		a.Title = in.Title
		a.Party = in.Party
		a.CreatedBy = p.UserID
		if e := s.event(r, tx, a.ID, p.UserID, "agreement.created", "agreement", a.ID); e != nil {
			return nil, e
		}
		return a, nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 201, response)
}
func (s *Server) getAgreement(w http.ResponseWriter, r *http.Request) {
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
	var a agreementView
	err = s.transact(r, p.UserID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT a.id::text,a.title,a.currency,a.state,a.revision,a.created_by::text,a.active_version_id::text,m.party FROM public.agreements a JOIN public.memberships m ON m.agreement_id=a.id AND m.user_id=$2 WHERE a.id=$1`, id, p.UserID).Scan(&a.ID, &a.Title, &a.Currency, &a.State, &a.Revision, &a.CreatedBy, &a.ActiveVersionID, &a.Party)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		err = inaccessible()
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, a)
}

func (s *Server) inviteToken(actorID, agreementID, key string) (string, []byte, error) {
	secret, err := hex.DecodeString(s.cfg.InvitationTokenSecret)
	if err != nil || len(secret) != 32 {
		return "", nil, apiFailure{503, "not_ready", "Invitation token signing is not configured."}
	}
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte("promiseledger-invitation-v1\x00" + actorID + "\x00" + strings.ToLower(agreementID) + "\x00" + key))
	token := hex.EncodeToString(mac.Sum(nil))
	d := sha256.Sum256([]byte(token))
	return token, d[:], nil
}

// Supabase's standard JWT does not guarantee an email_verified claim. Check the
// current Auth user before consuming an email-bound invitation.
func (s *Server) confirmedEmail(r *http.Request, p auth.Principal) (string, error) {
	if s.cfg.SupabaseURL == "" || s.cfg.SupabasePublishableKey == "" {
		return "", apiFailure{503, "auth_unavailable", "Invitation verification is not configured."}
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, s.cfg.SupabaseURL+"/auth/v1/user", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("apikey", s.cfg.SupabasePublishableKey)
	req.Header.Set("Authorization", r.Header.Get("Authorization"))
	response, err := s.authClient.Do(req)
	if err != nil {
		return "", apiFailure{503, "auth_unavailable", "Invitation verification is unavailable."}
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return "", apiFailure{403, "forbidden", "A verified matching email is required."}
	}
	var user struct {
		ID               string     `json:"id"`
		Email            string     `json:"email"`
		EmailConfirmedAt *time.Time `json:"email_confirmed_at"`
	}
	if err = json.NewDecoder(io.LimitReader(response.Body, 16<<10)).Decode(&user); err != nil {
		return "", apiFailure{503, "auth_unavailable", "Invitation verification failed."}
	}
	if user.ID != p.UserID || user.EmailConfirmedAt == nil || user.Email == "" || !strings.EqualFold(user.Email, p.Email) {
		return "", apiFailure{403, "forbidden", "A verified matching email is required."}
	}
	return user.Email, nil
}

func (s *Server) listInvites(w http.ResponseWriter, r *http.Request) {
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
	result := make([]map[string]any, 0)
	err = s.transact(r, p.UserID, func(tx pgx.Tx) error {
		a, e := locked(r.Context(), tx, id, p.UserID)
		if e != nil {
			return e
		}
		if a.CreatedBy != p.UserID {
			return apiFailure{403, "forbidden", "Only the creator can view invitations."}
		}
		rows, e := tx.Query(r.Context(), `SELECT id::text,intended_email,party,expires_at FROM public.invitations WHERE agreement_id=$1 AND consumed_at IS NULL AND revoked_at IS NULL AND expires_at>now() ORDER BY created_at DESC`, id)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var inviteID, email, party string
			var expiry time.Time
			if e = rows.Scan(&inviteID, &email, &party, &expiry); e != nil {
				return e
			}
			result = append(result, map[string]any{"id": inviteID, "email": email, "party": party, "expires_at": expiry})
		}
		return rows.Err()
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, result)
}
func (s *Server) createInvite(w http.ResponseWriter, r *http.Request) {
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
		Email string `json:"email"`
		Party string `json:"party"`
	}
	if err = decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	address, e := mail.ParseAddress(in.Email)
	if e != nil || address.Address != in.Email || len(in.Email) > 320 || (in.Party != "CLIENT" && in.Party != "PROVIDER") {
		s.fail(w, r, invalid("A valid email and opposite party are required."))
		return
	}
	if p.Email != "" && strings.EqualFold(p.Email, in.Email) {
		s.fail(w, r, invalid("You cannot invite yourself."))
		return
	}
	token, digest, err := s.inviteToken(p.UserID, id, r.Header.Get("Idempotency-Key"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var inviteID string
	expires := time.Now().UTC().Add(48 * time.Hour)
	response, err := s.transactReplay(r, p.UserID, "invitation.create:"+id, in, func() any { return map[string]any{"id": inviteID, "expires_at": expires} }, func(tx pgx.Tx) error {
		a, e := locked(r.Context(), tx, id, p.UserID)
		if e != nil {
			return e
		}
		if a.CreatedBy != p.UserID {
			return apiFailure{403, "forbidden", "Only the creator can invite."}
		}
		if a.State != "DRAFT" && a.State != "NEGOTIATING" {
			return conflict("Agreement is no longer open for invitations.")
		}
		if a.Party == in.Party {
			return invalid("Invite must use the opposite party.")
		}
		var occupied bool
		if e = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM public.memberships WHERE agreement_id=$1 AND party=$2)`, id, in.Party).Scan(&occupied); e != nil {
			return e
		}
		if occupied {
			return conflict("Counterparty has already joined.")
		}
		if _, e = tx.Exec(r.Context(), `UPDATE public.invitations SET revoked_at=now() WHERE agreement_id=$1 AND party=$2 AND consumed_at IS NULL AND revoked_at IS NULL`, id, in.Party); e != nil {
			return e
		}
		if e = tx.QueryRow(r.Context(), `INSERT INTO public.invitations(agreement_id,intended_email,party,created_by,token_digest,expires_at) VALUES($1,$2,$3,$4,$5,$6) RETURNING id::text`, id, in.Email, in.Party, p.UserID, digest, expires).Scan(&inviteID); e != nil {
			return e
		}
		return s.event(r, tx, id, p.UserID, "invitation.created", "invitation", inviteID)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var metadata struct {
		ID        string    `json:"id"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if err = json.Unmarshal(response, &metadata); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 201, map[string]any{"id": metadata.ID, "token": token, "expires_at": metadata.ExpiresAt})
}
func (s *Server) revokeInvite(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id, inviteID := r.PathValue("id"), r.PathValue("invite_id")
	if !validID(id) || !validID(inviteID) {
		s.fail(w, r, inaccessible())
		return
	}
	_, err = s.transactReplay(r, p.UserID, "invitation.revoke:"+id+":"+inviteID, map[string]string{"id": inviteID}, func() any { return map[string]any{} }, func(tx pgx.Tx) error {
		a, e := locked(r.Context(), tx, id, p.UserID)
		if e != nil {
			return e
		}
		if a.CreatedBy != p.UserID {
			return apiFailure{403, "forbidden", "Only the creator can revoke an invite."}
		}
		tag, e := tx.Exec(r.Context(), `UPDATE public.invitations SET revoked_at=now() WHERE agreement_id=$1 AND id=$2 AND consumed_at IS NULL AND revoked_at IS NULL`, id, inviteID)
		if e != nil {
			return e
		}
		if tag.RowsAffected() != 1 {
			return inaccessible()
		}
		return s.event(r, tx, id, p.UserID, "invitation.revoked", "invitation", inviteID)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(204)
}
func (s *Server) redeemInvite(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Token string `json:"token"`
	}
	if err = decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if len(in.Token) != 64 {
		s.fail(w, r, invalid("Invalid invitation token."))
		return
	}
	if _, e := hex.DecodeString(in.Token); e != nil {
		s.fail(w, r, invalid("Invalid invitation token."))
		return
	}
	digest := sha256.Sum256([]byte(in.Token))
	confirmedEmail, err := s.confirmedEmail(r, p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var id string
	response, err := s.transactReplay(r, p.UserID, "invitation.redeem", in, func() any { return map[string]string{"agreement_id": id} }, func(tx pgx.Tx) error {
		var outcome, inviteID, party string
		e := tx.QueryRow(r.Context(), `SELECT outcome,coalesce(agreement_id::text,''),coalesce(invitation_id::text,''),coalesce(party,'')
			FROM public.lock_invitation_for_redemption($1,$2)`, digest[:], confirmedEmail).Scan(&outcome, &id, &inviteID, &party)
		if e != nil {
			return e
		}
		switch outcome {
		case "missing":
			return apiFailure{404, "not_found", "Invitation not found."}
		case "forbidden":
			return apiFailure{403, "forbidden", "A matching counterparty email is required."}
		case "closed":
			return conflict("Invitation is no longer valid.")
		case "ready":
		default:
			return errors.New("unexpected invitation state")
		}
		if _, e = tx.Exec(r.Context(), `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,$3)`, id, p.UserID, party); e != nil {
			return e
		}
		if _, e = tx.Exec(r.Context(), `UPDATE public.invitations SET consumed_at=now() WHERE id=$1`, inviteID); e != nil {
			return e
		}
		if _, e = tx.Exec(r.Context(), `UPDATE public.agreements SET state='NEGOTIATING',revision=revision+1,updated_at=now() WHERE id=$1`, id); e != nil {
			return e
		}
		return s.event(r, tx, id, p.UserID, "invitation.redeemed", "invitation", inviteID)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, response)
}

func utcDeadline(due *time.Time) *time.Time {
	if due == nil {
		return nil
	}
	utc := due.UTC()
	return &utc
}

// Validate submitted terms and normalize accepted UTC representations before hashing or persistence.
func validateTerms(terms []termInput) error {
	if len(terms) < 1 || len(terms) > 50 {
		return invalid("Enter between 1 and 50 terms.")
	}
	seen := map[string]bool{}
	for i := range terms {
		t := &terms[i]
		if len(t.StableTermKey) < 1 || len(t.StableTermKey) > 120 || strings.TrimSpace(t.StableTermKey) != t.StableTermKey || seen[t.StableTermKey] || len(strings.TrimSpace(t.Description)) < 1 || len(t.Description) > 4000 || t.AmountMinor < 0 || t.AmountMinor > 9007199254740991 || t.ReviewDays < 0 || t.ReviewDays > 365 || t.PaymentDueDays < 0 || t.PaymentDueDays > 365 || len(t.AcceptanceCriteria) > 20 {
			return invalid("Invalid or duplicate agreement term.")
		}
		seen[t.StableTermKey] = true
		for _, c := range t.AcceptanceCriteria {
			if len(strings.TrimSpace(c)) < 1 || len(c) > 500 {
				return invalid("Invalid acceptance criterion.")
			}
		}
		if t.DueAt != nil {
			if _, offset := t.DueAt.Zone(); offset != 0 {
				return invalid("Due dates must use UTC.")
			}
			t.DueAt = utcDeadline(t.DueAt)
		}
	}
	return nil
}
func readTerms(ctx context.Context, tx pgx.Tx, id string) ([]termInput, error) {
	rows, err := tx.Query(ctx, `SELECT stable_term_key,description,acceptance_criteria,due_at,review_days,payment_due_days,amount_minor FROM public.terms WHERE version_id=$1 ORDER BY stable_term_key`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]termInput, 0)
	for rows.Next() {
		var t termInput
		var criteria []byte
		err = rows.Scan(&t.StableTermKey, &t.Description, &criteria, &t.DueAt, &t.ReviewDays, &t.PaymentDueDays, &t.AmountMinor)
		if err != nil {
			return nil, err
		}
		// PostgreSQL timestamptz stores an instant. pgx may decode it in time.Local.
		t.DueAt = utcDeadline(t.DueAt)
		if err = json.Unmarshal(criteria, &t.AcceptanceCriteria); err != nil {
			return nil, err
		}
		result = append(result, t)
	}
	return result, rows.Err()
}
func replaceTerms(ctx context.Context, tx pgx.Tx, agreementID, versionID string, terms []termInput) error {
	if _, err := tx.Exec(ctx, `DELETE FROM public.terms WHERE version_id=$1`, versionID); err != nil {
		return err
	}
	for _, t := range terms {
		if t.AcceptanceCriteria == nil {
			t.AcceptanceCriteria = []string{}
		}
		criteria, err := json.Marshal(t.AcceptanceCriteria)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO public.terms(agreement_id,version_id,stable_term_key,description,acceptance_criteria,due_at,review_days,payment_due_days,amount_minor) VALUES($1,$2,$3,$4,$5::jsonb,$6,$7,$8,$9)`, agreementID, versionID, t.StableTermKey, t.Description, criteria, t.DueAt, t.ReviewDays, t.PaymentDueDays, t.AmountMinor)
		if err != nil {
			return err
		}
	}
	return nil
}
func readVersions(ctx context.Context, tx pgx.Tx, id string) ([]versionView, error) {
	rows, err := tx.Query(ctx, `SELECT id::text,version_no,parent_id::text,change_type,state,author_id::text,encode(content_hash,'hex'),canonical_schema_version FROM public.versions WHERE agreement_id=$1 ORDER BY version_no`, id)
	if err != nil {
		return nil, err
	}
	versions := make([]versionView, 0)
	for rows.Next() {
		var v versionView
		err = rows.Scan(&v.ID, &v.VersionNo, &v.ParentID, &v.ChangeType, &v.State, &v.AuthorID, &v.ContentHash, &v.CanonicalSchemaVersion)
		if err != nil {
			rows.Close()
			return nil, err
		}
		versions = append(versions, v)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	for i := range versions {
		versions[i].Terms, err = readTerms(ctx, tx, versions[i].ID)
		if err != nil {
			return nil, err
		}
		versions[i].Approvals = []string{}
		approvalRows, e := tx.Query(ctx, `SELECT user_id::text FROM public.approvals WHERE version_id=$1 ORDER BY user_id`, versions[i].ID)
		if e != nil {
			return nil, e
		}
		for approvalRows.Next() {
			var user string
			if e = approvalRows.Scan(&user); e != nil {
				approvalRows.Close()
				return nil, e
			}
			versions[i].Approvals = append(versions[i].Approvals, user)
		}
		e = approvalRows.Err()
		approvalRows.Close()
		if e != nil {
			return nil, e
		}
	}
	return versions, nil
}
func (s *Server) listVersions(w http.ResponseWriter, r *http.Request) {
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
	var versions []versionView
	err = s.transact(r, p.UserID, func(tx pgx.Tx) error {
		if _, e := member(r.Context(), tx, id, p.UserID); e != nil {
			return e
		}
		var e error
		versions, e = readVersions(r.Context(), tx, id)
		return e
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, versions)
}
func (s *Server) createVersion(w http.ResponseWriter, r *http.Request) {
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
	var in versionInput
	if err = decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err = validateTerms(in.Terms); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.ParentID == nil || !validID(*in.ParentID) {
		s.fail(w, r, invalid("A parent version is required."))
		return
	}
	var versionID string
	var number int
	response, err := s.transactReplay(r, p.UserID, "version.create:"+id, in, func() any { return map[string]any{"id": versionID, "version_no": number} }, func(tx pgx.Tx) error {
		a, e := locked(r.Context(), tx, id, p.UserID)
		if e != nil {
			return e
		}
		if a.State == "ACTIVE" || a.State == "COMPLETED" || a.ActiveVersionID != nil {
			return conflict("Initial versions can no longer be created.")
		}
		if a.Revision != in.ExpectedRevision {
			return conflict("Agreement changed. Refresh and retry.")
		}
		var parentState string
		var parentNumber int
		e = tx.QueryRow(r.Context(), `SELECT state,version_no FROM public.versions WHERE agreement_id=$1 AND id=$2 AND change_type='INITIAL'`, id, *in.ParentID).Scan(&parentState, &parentNumber)
		if errors.Is(e, pgx.ErrNoRows) {
			return inaccessible()
		}
		if e != nil {
			return e
		}
		if parentState != "PROPOSED" {
			return conflict("Parent version must be proposed.")
		}
		var latest string
		e = tx.QueryRow(r.Context(), `SELECT id::text FROM public.versions WHERE agreement_id=$1 AND change_type='INITIAL' ORDER BY version_no DESC LIMIT 1`, id).Scan(&latest)
		if e != nil {
			return e
		}
		if latest != *in.ParentID {
			return conflict("Parent is not the latest version.")
		}
		if _, e = tx.Exec(r.Context(), `UPDATE public.versions SET state='REJECTED' WHERE id=$1`, *in.ParentID); e != nil {
			return e
		}
		number = parentNumber + 1
		e = tx.QueryRow(r.Context(), `INSERT INTO public.versions(agreement_id,version_no,parent_id,change_type,author_id) VALUES($1,$2,$3,'INITIAL',$4) RETURNING id::text`, id, number, *in.ParentID, p.UserID).Scan(&versionID)
		if e != nil {
			return e
		}
		if e = replaceTerms(r.Context(), tx, id, versionID, in.Terms); e != nil {
			return e
		}
		if _, e = tx.Exec(r.Context(), `UPDATE public.agreements SET revision=revision+1,updated_at=now() WHERE id=$1`, id); e != nil {
			return e
		}
		return s.event(r, tx, id, p.UserID, "version.created", "version", versionID)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 201, response)
}
func (s *Server) editVersion(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id, versionID := r.PathValue("id"), r.PathValue("version_id")
	if !validID(id) || !validID(versionID) {
		s.fail(w, r, inaccessible())
		return
	}
	var in versionInput
	if err = decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err = validateTerms(in.Terms); err != nil {
		s.fail(w, r, err)
		return
	}
	var revision int64
	response, err := s.transactReplay(r, p.UserID, "version.edit:"+id+":"+versionID, in, func() any { return map[string]any{"id": versionID, "revision": revision} }, func(tx pgx.Tx) error {
		a, e := locked(r.Context(), tx, id, p.UserID)
		if e != nil {
			return e
		}
		if a.Revision != in.ExpectedRevision {
			return conflict("Agreement changed. Refresh and retry.")
		}
		if a.ActiveVersionID != nil {
			return conflict("Initial draft editing is closed.")
		}
		var state string
		e = tx.QueryRow(r.Context(), `SELECT state FROM public.versions WHERE agreement_id=$1 AND id=$2 AND change_type='INITIAL'`, id, versionID).Scan(&state)
		if errors.Is(e, pgx.ErrNoRows) {
			return inaccessible()
		}
		if e != nil {
			return e
		}
		if state != "DRAFT" {
			return conflict("Only a draft version can be edited.")
		}
		if e = replaceTerms(r.Context(), tx, id, versionID, in.Terms); e != nil {
			return e
		}
		revision = a.Revision + 1
		if _, e = tx.Exec(r.Context(), `UPDATE public.agreements SET revision=$2,updated_at=now() WHERE id=$1`, id, revision); e != nil {
			return e
		}
		return s.event(r, tx, id, p.UserID, "version.edited", "version", versionID)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, response)
}
func canonicalContent(id, clientID, providerID string, terms []termInput) ([]byte, [32]byte, error) {
	payload := map[string]any{"schema_version": 1, "agreement_id": id, "currency": "INR", "client_id": clientID, "provider_id": providerID, "terms": terms}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, [32]byte{}, err
	}
	digest, body, err := canonical.Hash(encoded)
	return body, digest, err
}
func (s *Server) proposeVersion(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id, versionID := r.PathValue("id"), r.PathValue("version_id")
	if !validID(id) || !validID(versionID) {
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
	var hash string
	var revision int64
	response, err := s.transactReplay(r, p.UserID, "version.propose:"+id+":"+versionID, in, func() any {
		return map[string]any{"id": versionID, "content_hash": hash, "canonical_schema_version": 1, "revision": revision}
	}, func(tx pgx.Tx) error {
		a, e := locked(r.Context(), tx, id, p.UserID)
		if e != nil {
			return e
		}
		if a.Revision != in.ExpectedRevision {
			return conflict("Agreement changed. Refresh and retry.")
		}
		if a.ActiveVersionID != nil {
			return conflict("Initial proposal is closed.")
		}
		var state string
		e = tx.QueryRow(r.Context(), `SELECT state FROM public.versions WHERE agreement_id=$1 AND id=$2 AND change_type='INITIAL'`, id, versionID).Scan(&state)
		if errors.Is(e, pgx.ErrNoRows) {
			return inaccessible()
		}
		if e != nil {
			return e
		}
		if state != "DRAFT" {
			return conflict("Only a draft can be proposed.")
		}
		terms, e := readTerms(r.Context(), tx, versionID)
		if e != nil {
			return e
		}
		if e = validateTerms(terms); e != nil {
			return e
		}
		var clientID, providerID string
		e = tx.QueryRow(r.Context(), `SELECT user_id::text FROM public.memberships WHERE agreement_id=$1 AND party='CLIENT'`, id).Scan(&clientID)
		if errors.Is(e, pgx.ErrNoRows) {
			return conflict("Both parties must join before proposal.")
		}
		if e != nil {
			return e
		}
		e = tx.QueryRow(r.Context(), `SELECT user_id::text FROM public.memberships WHERE agreement_id=$1 AND party='PROVIDER'`, id).Scan(&providerID)
		if errors.Is(e, pgx.ErrNoRows) {
			return conflict("Both parties must join before proposal.")
		}
		if e != nil {
			return e
		}
		body, digest, e := canonicalContent(id, clientID, providerID, terms)
		if e != nil {
			return e
		}
		hash = hex.EncodeToString(digest[:])
		if _, e = tx.Exec(r.Context(), `UPDATE public.versions SET state='PROPOSED',canonical_json=$2::jsonb,content_hash=$3,proposed_at=now() WHERE id=$1`, versionID, body, digest[:]); e != nil {
			return e
		}
		revision = a.Revision + 1
		if _, e = tx.Exec(r.Context(), `UPDATE public.agreements SET state='NEGOTIATING',revision=$2,updated_at=now() WHERE id=$1`, id, revision); e != nil {
			return e
		}
		return s.event(r, tx, id, p.UserID, "version.proposed", "version", versionID)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, response)
}
func (s *Server) approveVersion(w http.ResponseWriter, r *http.Request) {
	p, err := s.actor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id, versionID := r.PathValue("id"), r.PathValue("version_id")
	if !validID(id) || !validID(versionID) {
		s.fail(w, r, inaccessible())
		return
	}
	var in struct {
		AgreementID            string `json:"agreement_id"`
		VersionID              string `json:"version_id"`
		CanonicalSchemaVersion int    `json:"canonical_schema_version"`
		ContentHash            string `json:"content_hash"`
		ExpectedRevision       int64  `json:"expected_revision"`
	}
	if err = decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.AgreementID != id || in.VersionID != versionID || in.CanonicalSchemaVersion != 1 || len(in.ContentHash) != 64 {
		s.fail(w, r, invalid("Approval identity and hash are required."))
		return
	}
	var active bool
	var revision int64
	response, err := s.transactReplay(r, p.UserID, "version.approve:"+id+":"+versionID, in, func() any { return map[string]any{"id": versionID, "active": active, "revision": revision} }, func(tx pgx.Tx) error {
		a, e := locked(r.Context(), tx, id, p.UserID)
		if e != nil {
			return e
		}
		if a.Revision != in.ExpectedRevision {
			return conflict("Agreement changed. Refresh and retry.")
		}
		if a.State != "NEGOTIATING" || a.ActiveVersionID != nil {
			return conflict("Agreement is no longer awaiting initial approval.")
		}
		var state string
		var storedHash []byte
		var storedJSON []byte
		var schema int
		e = tx.QueryRow(r.Context(), `SELECT state,content_hash,canonical_json,canonical_schema_version FROM public.versions WHERE agreement_id=$1 AND id=$2 AND change_type='INITIAL'`, id, versionID).Scan(&state, &storedHash, &storedJSON, &schema)
		if errors.Is(e, pgx.ErrNoRows) {
			return inaccessible()
		}
		if e != nil {
			return e
		}
		if state != "PROPOSED" || schema != 1 {
			return conflict("Version is not open for approval.")
		}
		computed, _, e := canonical.Hash(storedJSON)
		if e != nil {
			return e
		}
		if !strings.EqualFold(hex.EncodeToString(computed[:]), in.ContentHash) || !strings.EqualFold(hex.EncodeToString(storedHash), in.ContentHash) {
			return conflict("Version content hash changed.")
		}
		var exists bool
		e = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM public.approvals WHERE version_id=$1 AND user_id=$2)`, versionID, p.UserID).Scan(&exists)
		if e != nil {
			return e
		}
		if exists {
			return conflict("This party has already approved this version.")
		}
		if _, e = tx.Exec(r.Context(), `INSERT INTO public.approvals(agreement_id,version_id,user_id,content_hash) VALUES($1,$2,$3,$4)`, id, versionID, p.UserID, storedHash); e != nil {
			return e
		}
		var count int
		e = tx.QueryRow(r.Context(), `SELECT count(*) FROM public.approvals WHERE version_id=$1`, versionID).Scan(&count)
		if e != nil {
			return e
		}
		if count == 2 {
			if _, e = tx.Exec(r.Context(), `UPDATE public.versions SET state='ACTIVE' WHERE id=$1`, versionID); e != nil {
				return e
			}
			if _, e = tx.Exec(r.Context(), `INSERT INTO public.obligations(agreement_id,term_id,stable_term_key) SELECT agreement_id,id,stable_term_key FROM public.terms WHERE version_id=$1`, versionID); e != nil {
				return e
			}
			if _, e = tx.Exec(r.Context(), `UPDATE public.agreements SET state='ACTIVE',active_version_id=$2 WHERE id=$1`, id, versionID); e != nil {
				return e
			}
			active = true
		}
		revision = a.Revision + 1
		if _, e = tx.Exec(r.Context(), `UPDATE public.agreements SET revision=$2,updated_at=now() WHERE id=$1`, id, revision); e != nil {
			return e
		}
		return s.event(r, tx, id, p.UserID, "version.approved", "version", versionID)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, response)
}
