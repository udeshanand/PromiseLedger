package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/promiseledger/promiseledger/backend/internal/config"
	"github.com/promiseledger/promiseledger/backend/internal/database"
)

func TestPhase3PostgresSubmissionPaymentsAndReports(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not configured; Phase 3 PostgreSQL lifecycle check skipped")
	}
	if err := database.ValidateTestDatabaseURL(url); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := database.RunMigrations(ctx, pool); err != nil {
		t.Fatal(err)
	}

	client, provider, outsider := phase3PostgresUsers(t, ctx, pool)
	agreement, _, obligation := phase3ActiveFixture(t, ctx, pool, client, provider)
	secret := "fixture-only-phase3-secret-123456789"
	cfg := config.Config{JWTIssuer: "https://fixture.invalid/auth/v1", JWKSURL: "https://fixture.invalid/jwks", JWTAudience: "authenticated", JWTAlgorithms: []string{"HS256"}, JWTHS256Secret: secret, RequestTimeoutSec: 10, BodyLimitBytes: 4096, InvitationTokenSecret: strings.Repeat("cd", 32), SupabaseURL: "https://fixture.invalid", SupabasePublishableKey: "fixture-public"}
	server := httptest.NewServer(NewServer(cfg, applicationTestPool(t, pool), nil).Handler())
	defer server.Close()
	request := func(actor, method, path, key string, body any) (int, map[string]any, string) {
		t.Helper()
		var data []byte
		if body != nil {
			encoded, marshalErr := json.Marshal(body)
			if marshalErr != nil {
				t.Fatal(marshalErr)
			}
			data = encoded
		}
		req, err := http.NewRequest(method, server.URL+path, bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		claims := jwt.MapClaims{"iss": cfg.JWTIssuer, "aud": cfg.JWTAudience, "sub": actor, "exp": time.Now().Add(time.Minute).Unix()}
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var result map[string]any
		if resp.Header.Get("Content-Type") == "text/html; charset=utf-8" {
			var raw bytes.Buffer
			_, _ = raw.ReadFrom(resp.Body)
			return resp.StatusCode, nil, raw.String()
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			t.Fatalf("decode HTTP %d response: %v", resp.StatusCode, err)
		}
		return resp.StatusCode, result, ""
	}

	status, _, _ := request(outsider, http.MethodGet, "/api/v1/agreements/"+agreement+"/obligations", "", nil)
	if status != http.StatusNotFound {
		t.Fatalf("unrelated user obligation list status=%d, want 404", status)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/obligations/"+obligation+"/submissions", "client-submit-0001", map[string]any{"note": "not provider"})
	if status != http.StatusForbidden {
		t.Fatalf("client submission status=%d, want 403", status)
	}
	status, submission, _ := request(provider, http.MethodPost, "/api/v1/obligations/"+obligation+"/submissions", "provider-submit-0001", map[string]any{"note": "First synthetic delivery"})
	if status != http.StatusCreated {
		t.Fatalf("provider submission status=%d: %v", status, submission)
	}
	submissionID := submission["id"].(string)
	status, _, _ = request(client, http.MethodPost, "/api/v1/submissions/"+submissionID+"/review", "client-review-0001", map[string]any{"decision": "REVISION_REQUESTED", "reason": "Please revise the synthetic copy."})
	if status != http.StatusOK {
		t.Fatalf("revision review status=%d", status)
	}
	status, second, _ := request(provider, http.MethodPost, "/api/v1/obligations/"+obligation+"/submissions", "provider-submit-0002", map[string]any{"note": "Revised synthetic delivery"})
	if status != http.StatusCreated || second["revision_no"] != float64(2) {
		t.Fatalf("revision submission status=%d value=%v", status, second)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/submissions/"+second["id"].(string)+"/review", "client-review-0002", map[string]any{"decision": "ACCEPTED"})
	if status != http.StatusOK {
		t.Fatalf("accept review status=%d", status)
	}
	var obligationState string
	var submissionCount int
	if err := pool.QueryRow(ctx, `SELECT o.state,(SELECT count(*) FROM public.submissions s WHERE s.obligation_id=o.id) FROM public.obligations o WHERE o.id=$1`, obligation).Scan(&obligationState, &submissionCount); err != nil {
		t.Fatal(err)
	}
	if obligationState != "ACCEPTED" || submissionCount != 2 {
		t.Fatalf("submission history/state=%d/%s, want 2/ACCEPTED", submissionCount, obligationState)
	}
	status, _, _ = request(provider, http.MethodPost, "/api/v1/obligations/"+obligation+"/payments", "provider-pay-0001", map[string]any{"amount_minor": 1, "currency": "INR"})
	if status != http.StatusForbidden {
		t.Fatalf("provider payment report status=%d, want 403", status)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/obligations/"+obligation+"/payments", "client-pay-invalid-001", map[string]any{"amount_minor": 0, "currency": "INR"})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("zero payment status=%d, want 422", status)
	}
	status, payment, _ := request(client, http.MethodPost, "/api/v1/obligations/"+obligation+"/payments", "client-pay-0001", map[string]any{"amount_minor": 30000, "currency": "INR", "reference": "synthetic-invoice"})
	if status != http.StatusCreated {
		t.Fatalf("client payment report status=%d: %v", status, payment)
	}
	paymentID := payment["id"].(string)
	status, _, _ = request(provider, http.MethodPost, "/api/v1/payments/"+paymentID+"/confirm", "provider-pay-confirm-0001", map[string]any{"decision": "DISPUTE"})
	if status != http.StatusOK {
		t.Fatalf("provider payment dispute status=%d", status)
	}
	status, correction, _ := request(client, http.MethodPost, "/api/v1/payments/"+paymentID+"/corrections", "client-correction-0001", map[string]any{"amount_minor": 25000, "currency": "INR", "reference": "synthetic-corrected-invoice"})
	if status != http.StatusCreated {
		t.Fatalf("correction proposal status=%d: %v", status, correction)
	}
	correctionID, correctionHash := correction["id"].(string), correction["content_hash"].(string)
	status, _, _ = request(provider, http.MethodPost, "/api/v1/payments/"+correctionID+"/correction-approvals", "provider-correction-bad-hash", map[string]any{"content_hash": strings.Repeat("00", 32)})
	if status != http.StatusConflict {
		t.Fatalf("wrong correction hash status=%d, want 409", status)
	}
	var wrongHashApprovals int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.correction_approvals WHERE payment_id=$1`, correctionID).Scan(&wrongHashApprovals); err != nil {
		t.Fatal(err)
	}
	if wrongHashApprovals != 0 {
		t.Fatalf("wrong-hash approval left %d rows", wrongHashApprovals)
	}
	approvalStart := make(chan struct{})
	approvalResults := make(chan int, 2)
	for _, approval := range []struct{ actor, key string }{{client, "client-correction-approval"}, {provider, "provider-correction-approval"}} {
		go func(actor, key string) {
			<-approvalStart
			status, _, _ := request(actor, http.MethodPost, "/api/v1/payments/"+correctionID+"/correction-approvals", key, map[string]any{"content_hash": correctionHash})
			approvalResults <- status
		}(approval.actor, approval.key)
	}
	close(approvalStart)
	for i := 0; i < 2; i++ {
		if status := <-approvalResults; status != http.StatusOK {
			t.Fatalf("concurrent bilateral correction approval status=%d", status)
		}
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/payments/"+correctionID+"/correction-approvals", "client-correction-approval", map[string]any{"content_hash": correctionHash})
	if status != http.StatusOK {
		t.Fatalf("same-key correction approval replay status=%d want 200", status)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/payments/"+correctionID+"/correction-approvals", "client-correction-approval-duplicate", map[string]any{"content_hash": correctionHash})
	if status != http.StatusConflict {
		t.Fatalf("duplicate correction approval with new key status=%d want 409", status)
	}
	var originalState, correctionState string
	if err := pool.QueryRow(ctx, `SELECT original.state,replacement.state FROM public.payments original JOIN public.payments replacement ON replacement.replacement_of_payment_id=original.id WHERE original.id=$1`, paymentID).Scan(&originalState, &correctionState); err != nil {
		t.Fatal(err)
	}
	if originalState != "DISPUTED" || correctionState != "REPORTED" {
		t.Fatalf("correction activation states original=%s replacement=%s", originalState, correctionState)
	}
	confirmStart := make(chan struct{})
	confirmResults := make(chan int, 2)
	var confirmWG sync.WaitGroup
	for _, key := range []string{"provider-correction-confirm-001", "provider-correction-confirm-002"} {
		confirmWG.Add(1)
		go func(key string) {
			defer confirmWG.Done()
			<-confirmStart
			status, _, _ := request(provider, http.MethodPost, "/api/v1/payments/"+correctionID+"/confirm", key, map[string]any{"decision": "CONFIRM"})
			confirmResults <- status
		}(key)
	}
	close(confirmStart)
	confirmWG.Wait()
	close(confirmResults)
	confirmedResponses, conflictResponses := 0, 0
	for status := range confirmResults {
		if status == http.StatusOK {
			confirmedResponses++
		} else if status == http.StatusConflict {
			conflictResponses++
		} else {
			t.Fatalf("concurrent confirmation returned HTTP %d", status)
		}
	}
	if confirmedResponses != 1 || conflictResponses != 1 {
		t.Fatalf("concurrent confirmation responses success=%d conflict=%d", confirmedResponses, conflictResponses)
	}
	var confirmed int64
	if err := pool.QueryRow(ctx, `SELECT COALESCE(sum(amount_minor),0) FROM public.payments WHERE obligation_id=$1 AND state='CONFIRMED'`, obligation).Scan(&confirmed); err != nil {
		t.Fatal(err)
	}
	if confirmed != 25000 {
		t.Fatalf("confirmed corrected amount=%d want=25000 INR minor units", confirmed)
	}
	status, activity, _ := request(client, http.MethodGet, "/api/v1/agreements/"+agreement+"/activity?limit=1000", "", nil)
	if status != http.StatusOK {
		t.Fatalf("activity status=%d", status)
	}
	if items, ok := activity["items"].([]any); !ok || len(items) > 100 {
		t.Fatalf("activity result is not bounded to 100 events: %v", activity["items"])
	}
	status, _, _ = request(client, http.MethodGet, "/api/v1/agreements/"+agreement+"/activity?cursor=invalid", "", nil)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("invalid activity cursor status=%d want 422", status)
	}
	status, _, report := request(client, http.MethodGet, "/api/v1/agreements/"+agreement+"/report", "", nil)
	if status != http.StatusOK || !strings.Contains(report, "&lt;script&gt;") || strings.Contains(report, "private_object_key") || !strings.Contains(report, "250.00 INR") {
		t.Fatalf("report status=%d failed escaping/privacy checks", status)
	}
	var events int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.audit_events WHERE agreement_id=$1 AND action IN ('submission.created','submission.reviewed','payment.reported','payment.disputed','payment.correction_proposed','payment.correction_approved','payment.confirmed')`, agreement).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events != 10 {
		t.Fatalf("Phase 3 audit events=%d want=10", events)
	}
}

func phase3PostgresUsers(t *testing.T, ctx context.Context, pool *pgxpool.Pool) (client, provider, outsider string) {
	t.Helper()
	for _, id := range []*string{&client, &provider, &outsider} {
		if err := pool.QueryRow(ctx, `INSERT INTO public.profiles(id) VALUES(gen_random_uuid()) RETURNING id::text`).Scan(id); err != nil {
			t.Fatal(err)
		}
	}
	return
}

func phase3ActiveFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool, client, provider string) (agreement, version, obligation string) {
	return phase3ActiveFixtureWithDue(t, ctx, pool, client, provider, nil)
}

func phase3ActiveFixtureWithDue(t *testing.T, ctx context.Context, pool *pgxpool.Pool, client, provider string, dueAt *time.Time) (agreement, version, obligation string) {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRow(ctx, `INSERT INTO public.agreements(created_by,title) VALUES($1,'<script>synthetic report</script>') RETURNING id::text`, client).Scan(&agreement); err == nil {
		_, err = tx.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'CLIENT'),($1,$3,'PROVIDER')`, agreement, client, provider)
	}
	if err == nil {
		err = tx.QueryRow(ctx, `INSERT INTO public.versions(agreement_id,version_no,change_type,author_id) VALUES($1,1,'INITIAL',$2) RETURNING id::text`, agreement, client).Scan(&version)
	}
	term := termInput{StableTermKey: "delivery", Description: "Build <script>synthetic</script>", AcceptanceCriteria: []string{"Synthetic check"}, AmountMinor: 50000}
	var termID string
	if err == nil {
		err = tx.QueryRow(ctx, `INSERT INTO public.terms(agreement_id,version_id,stable_term_key,description,acceptance_criteria,due_at,amount_minor) VALUES($1,$2,$3,$4,$5::jsonb,$6,$7) RETURNING id::text`, agreement, version, term.StableTermKey, term.Description, `["Synthetic check"]`, dueAt, term.AmountMinor).Scan(&termID)
	}
	if err == nil {
		_, err = tx.Exec(ctx, `UPDATE public.versions SET state='PROPOSED',canonical_json='{}'::jsonb,content_hash=decode(repeat('ab',32),'hex'),proposed_at=now() WHERE id=$1`, version)
	}
	if err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx, err = pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO public.approvals(agreement_id,version_id,user_id,content_hash) VALUES($1,$2,$3,decode(repeat('ab',32),'hex')),($1,$2,$4,decode(repeat('ab',32),'hex'))`, agreement, version, client, provider); err == nil {
		_, err = tx.Exec(ctx, `UPDATE public.versions SET state='ACTIVE' WHERE id=$1`, version)
	}
	if err == nil {
		_, err = tx.Exec(ctx, `UPDATE public.agreements SET state='ACTIVE',active_version_id=$2 WHERE id=$1`, agreement, version)
	}
	if err == nil {
		err = tx.QueryRow(ctx, `INSERT INTO public.obligations(agreement_id,term_id,stable_term_key) VALUES($1,$2,'delivery') RETURNING id::text`, agreement, termID).Scan(&obligation)
	}
	if err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return
}
