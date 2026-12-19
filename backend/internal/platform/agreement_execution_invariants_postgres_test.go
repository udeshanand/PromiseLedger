package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/promiseledger/promiseledger/backend/internal/config"
	"github.com/promiseledger/promiseledger/backend/internal/database"
)

type phase3PGRequest func(actor, method, path, key string, body any) (int, map[string]any, string)

func phase3PostgresHarness(t *testing.T) (context.Context, *pgxpool.Pool, phase3PGRequest) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not configured; Phase 3 PostgreSQL lifecycle check skipped")
	}
	if err := database.ValidateTestDatabaseURL(url); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := database.RunMigrations(ctx, pool); err != nil {
		t.Fatal(err)
	}
	secret := "fixture-only-phase3-secret-123456789"
	cfg := config.Config{JWTIssuer: "https://fixture.invalid/auth/v1", JWKSURL: "https://fixture.invalid/jwks", JWTAudience: "authenticated", JWTAlgorithms: []string{"HS256"}, JWTHS256Secret: secret, RequestTimeoutSec: 10, BodyLimitBytes: 4096, InvitationTokenSecret: strings.Repeat("cd", 32), SupabaseURL: "https://fixture.invalid", SupabasePublishableKey: "fixture-public"}
	server := httptest.NewServer(NewServer(cfg, applicationTestPool(t, pool), nil).Handler())
	t.Cleanup(server.Close)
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
		req, reqErr := http.NewRequest(method, server.URL+path, bytes.NewReader(data))
		if reqErr != nil {
			t.Fatal(reqErr)
		}
		claims := jwt.MapClaims{"iss": cfg.JWTIssuer, "aud": cfg.JWTAudience, "sub": actor, "exp": time.Now().Add(time.Minute).Unix()}
		token, signErr := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
		if signErr != nil {
			t.Fatal(signErr)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		resp, doErr := server.Client().Do(req)
		if doErr != nil {
			t.Fatal(doErr)
		}
		defer resp.Body.Close()
		if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
			var raw bytes.Buffer
			_, _ = raw.ReadFrom(resp.Body)
			return resp.StatusCode, nil, raw.String()
		}
		var decoded any
		if decErr := json.NewDecoder(resp.Body).Decode(&decoded); decErr != nil {
			t.Fatalf("decode HTTP %d response: %v", resp.StatusCode, decErr)
		}
		result, ok := decoded.(map[string]any)
		if !ok {
			if items, isArray := decoded.([]any); isArray {
				result = map[string]any{"items": items}
			} else {
				t.Fatalf("decode HTTP %d response: expected object or array, got %T", resp.StatusCode, decoded)
			}
		}
		return resp.StatusCode, result, ""
	}
	return ctx, pool, request
}

func phase3Revision(t *testing.T, ctx context.Context, pool *pgxpool.Pool, agreement string) int64 {
	t.Helper()
	var revision int64
	if err := pool.QueryRow(ctx, `SELECT revision FROM public.agreements WHERE id=$1`, agreement).Scan(&revision); err != nil {
		t.Fatal(err)
	}
	return revision
}

func TestPhase3PostgresSubmissionRoleAndEvidenceTransaction(t *testing.T) {
	ctx, pool, request := phase3PostgresHarness(t)
	client, provider, outsider := phase3PostgresUsers(t, ctx, pool)
	agreement, _, obligation := phase3ActiveFixture(t, ctx, pool, client, provider)
	var evidenceID string
	if err := pool.QueryRow(ctx, `INSERT INTO public.evidence(agreement_id,obligation_id,private_object_key,original_filename,sha256,size_bytes,media_type,uploaded_by) VALUES($1,$2,'agreements/'||gen_random_uuid()::text||'/objects/'||gen_random_uuid()::text,'proof.txt',decode(repeat('ab',32),'hex'),8,'text/plain',$3) RETURNING id::text`, agreement, obligation, provider).Scan(&evidenceID); err != nil {
		t.Fatal(err)
	}
	for actor, party := range map[string]string{client: "CLIENT", provider: "PROVIDER"} {
		status, detail, _ := request(actor, http.MethodGet, "/api/v1/agreements/"+agreement, "", nil)
		if status != http.StatusOK || detail["party"] != party {
			t.Fatalf("%s agreement detail: HTTP %d, party=%v", party, status, detail["party"])
		}
		status, result, _ := request(actor, http.MethodGet, "/api/v1/agreements/"+agreement+"/obligations", "", nil)
		if status != http.StatusOK {
			t.Fatalf("%s obligation list: HTTP %d", party, status)
		}
		items := result["items"].([]any)
		if len(items) != 1 || items[0].(map[string]any)["id"] != obligation || items[0].(map[string]any)["responsible_party"] != "PROVIDER" {
			t.Fatalf("%s obligation list did not contain the shared Provider obligation", party)
		}
	}
	path := "/api/v1/obligations/" + obligation + "/submissions"
	body := map[string]any{"note": "Synthetic delivery", "evidence_ids": []string{evidenceID}}
	before := phase3Revision(t, ctx, pool, agreement)
	for _, attempt := range []struct {
		actor, key string
		want       int
	}{{client, "denied-client-submit", http.StatusForbidden}, {outsider, "denied-outsider-submit", http.StatusNotFound}} {
		status, _, _ := request(attempt.actor, http.MethodPost, path, attempt.key, body)
		if status != attempt.want {
			t.Fatalf("unauthorized submission: HTTP %d, want %d", status, attempt.want)
		}
	}
	var submissions, linked, events, deniedKeys int
	var state string
	if err := pool.QueryRow(ctx, `SELECT o.state,(SELECT count(*) FROM public.submissions WHERE obligation_id=o.id),(SELECT count(*) FROM public.evidence WHERE id=$2 AND submission_id IS NOT NULL),(SELECT count(*) FROM public.audit_events WHERE agreement_id=o.agreement_id AND action='submission.created') FROM public.obligations o WHERE o.id=$1`, obligation, evidenceID).Scan(&state, &submissions, &linked, &events); err != nil {
		t.Fatal(err)
	}
	if state != "PENDING" || submissions != 0 || linked != 0 || events != 0 || phase3Revision(t, ctx, pool, agreement) != before {
		t.Fatalf("denied request changed state=%s submissions=%d links=%d audit=%d or revision", state, submissions, linked, events)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.idempotency_keys WHERE actor_id IN ($1,$2) AND key IN ('denied-client-submit','denied-outsider-submit')`, client, outsider).Scan(&deniedKeys); err != nil || deniedKeys != 0 {
		t.Fatalf("denied submission idempotency keys=%d err=%v", deniedKeys, err)
	}
	status, submission, _ := request(provider, http.MethodPost, path, "allowed-provider-submit", body)
	if status != http.StatusCreated {
		t.Fatalf("Provider submission: HTTP %d", status)
	}
	submissionID := submission["id"].(string)
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.evidence WHERE id=$1 AND submission_id=$2`, evidenceID, submissionID).Scan(&linked); err != nil || linked != 1 {
		t.Fatalf("Provider submission evidence linkage=%d, err=%v", linked, err)
	}
	status, _, _ = request(provider, http.MethodPost, "/api/v1/submissions/"+submissionID+"/review", "denied-provider-review", map[string]any{"decision": "ACCEPTED"})
	if status != http.StatusForbidden {
		t.Fatalf("Provider reviewing own submission HTTP %d, want 403", status)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/submissions/"+submissionID+"/review", "allowed-client-review", map[string]any{"decision": "REVISION_REQUESTED", "reason": "Synthetic revision"})
	if status != http.StatusOK {
		t.Fatalf("Client revision request HTTP %d, want 200", status)
	}
	status, revised, _ := request(provider, http.MethodPost, path, "allowed-provider-revision", map[string]any{"note": "Revised work"})
	if status != http.StatusCreated || revised["revision_no"] != float64(2) {
		t.Fatalf("Provider resubmission HTTP %d, revision=%v", status, revised["revision_no"])
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/submissions/"+revised["id"].(string)+"/review", "allowed-client-accept", map[string]any{"decision": "ACCEPTED"})
	if status != http.StatusOK {
		t.Fatalf("Client acceptance HTTP %d, want 200", status)
	}
	if err := pool.QueryRow(ctx, `SELECT o.state,(SELECT count(*) FROM public.submissions WHERE obligation_id=o.id) FROM public.obligations o WHERE o.id=$1`, obligation).Scan(&state, &submissions); err != nil || state != "ACCEPTED" || submissions != 2 {
		t.Fatalf("valid revision/acceptance state=%s submissions=%d err=%v", state, submissions, err)
	}
	t.Log("CLIENT submission 403, outsider 404, no persisted effects; Provider 201, Client revision and acceptance 200, two persisted submissions")
}

func TestPhase3PostgresAmendmentActivationAndHistoryGuard(t *testing.T) {
	ctx, pool, request := phase3PostgresHarness(t)
	client, provider, _ := phase3PostgresUsers(t, ctx, pool)
	agreement, activeVersion, obligation := phase3ActiveFixture(t, ctx, pool, client, provider)
	terms := []map[string]any{{"stable_term_key": "delivery", "description": "Updated synthetic delivery", "acceptance_criteria": []string{"Updated check"}, "amount_minor": 62500, "review_days": 5, "payment_due_days": 10}, {"stable_term_key": "followup", "description": "New synthetic follow-up", "acceptance_criteria": []string{"Follow-up check"}, "amount_minor": 12500}}
	status, proposed, _ := request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/amendments", "amend-create-0001", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement), "terms": terms})
	if status != http.StatusCreated {
		t.Fatalf("amendment proposal status=%d response=%v", status, proposed)
	}
	amendmentID, hash := proposed["id"].(string), proposed["content_hash"].(string)
	approvalRevision := phase3Revision(t, ctx, pool, agreement)
	startApproval := make(chan struct{})
	type approvalResult struct {
		actor string
		code  int
	}
	approvalResults := make(chan approvalResult, 2)
	for _, vote := range []struct{ actor, key string }{{client, "amend-concurrent-client"}, {provider, "amend-concurrent-provider"}} {
		go func(actor, key string) {
			<-startApproval
			code, _, _ := request(actor, http.MethodPost, "/api/v1/amendments/"+amendmentID+"/approve", key, map[string]any{"content_hash": hash, "expected_revision": approvalRevision})
			approvalResults <- approvalResult{actor: actor, code: code}
		}(vote.actor, vote.key)
	}
	close(startApproval)
	firstApproval, secondApproval := <-approvalResults, <-approvalResults
	if !((firstApproval.code == http.StatusOK && secondApproval.code == http.StatusConflict) || (firstApproval.code == http.StatusConflict && secondApproval.code == http.StatusOK)) {
		t.Fatalf("concurrent amendment approval statuses=%d,%d", firstApproval.code, secondApproval.code)
	}
	approvedActor, remainingActor := firstApproval.actor, secondApproval.actor
	if firstApproval.code == http.StatusConflict {
		approvedActor, remainingActor = secondApproval.actor, firstApproval.actor
	}
	status, _, _ = request(remainingActor, http.MethodPost, "/api/v1/amendments/"+amendmentID+"/approve", "amend-approve-retry", map[string]any{"content_hash": hash, "expected_revision": phase3Revision(t, ctx, pool, agreement)})
	if status != http.StatusOK {
		t.Fatalf("second amendment approval retry status=%d", status)
	}
	status, _, _ = request(approvedActor, http.MethodPost, "/api/v1/amendments/"+amendmentID+"/approve", "amend-approve-duplicate", map[string]any{"content_hash": hash, "expected_revision": phase3Revision(t, ctx, pool, agreement)})
	if status != http.StatusConflict {
		t.Fatalf("duplicate same-party amendment approval status=%d", status)
	}
	var currentVersion, oldState, obligationTerm, termDescription string
	var obligations int
	if err := pool.QueryRow(ctx, `SELECT a.active_version_id::text,v.state,o.term_id::text,t.description FROM public.agreements a JOIN public.versions v ON v.id=$2 JOIN public.obligations o ON o.id=$3 JOIN public.terms t ON t.id=o.term_id WHERE a.id=$1`, agreement, activeVersion, obligation).Scan(&currentVersion, &oldState, &obligationTerm, &termDescription); err != nil {
		t.Fatal(err)
	}
	if currentVersion != amendmentID || oldState != "SUPERSEDED" || termDescription != "Updated synthetic delivery" {
		t.Fatalf("atomic amendment activation active=%s prior=%s description=%q", currentVersion, oldState, termDescription)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.obligations WHERE agreement_id=$1 AND state<>'SUPERSEDED'`, agreement).Scan(&obligations); err != nil {
		t.Fatal(err)
	}
	if obligations != 2 {
		t.Fatalf("active obligations=%d want=2 after retained plus added term", obligations)
	}

	// A separate agreement with submission history must reject changed terms and roll back the last approval.
	client2, provider2, _ := phase3PostgresUsers(t, ctx, pool)
	agreement2, _, obligation2 := phase3ActiveFixture(t, ctx, pool, client2, provider2)
	status, submission, _ := request(provider2, http.MethodPost, "/api/v1/obligations/"+obligation2+"/submissions", "amend-history-submit", map[string]any{"note": "synthetic historical delivery"})
	if status != http.StatusCreated {
		t.Fatalf("historical submission status=%d", status)
	}
	_ = submission
	historyTerms := []map[string]any{{"stable_term_key": "delivery", "description": "Must not rewrite history", "acceptance_criteria": []string{"New check"}, "amount_minor": 62500}}
	status, blocked, _ := request(client2, http.MethodPost, "/api/v1/agreements/"+agreement2+"/amendments", "amend-history-create", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement2), "terms": historyTerms})
	if status != http.StatusCreated {
		t.Fatalf("historical amendment proposal status=%d response=%v", status, blocked)
	}
	versionID, versionHash := blocked["id"].(string), blocked["content_hash"].(string)
	status, _, _ = request(client2, http.MethodPost, "/api/v1/amendments/"+versionID+"/approve", "amend-history-first", map[string]any{"content_hash": versionHash, "expected_revision": phase3Revision(t, ctx, pool, agreement2)})
	if status != http.StatusOK {
		t.Fatalf("historical amendment first approval status=%d", status)
	}
	status, _, _ = request(provider2, http.MethodPost, "/api/v1/amendments/"+versionID+"/approve", "amend-history-second", map[string]any{"content_hash": versionHash, "expected_revision": phase3Revision(t, ctx, pool, agreement2)})
	if status != http.StatusConflict {
		t.Fatalf("amendment changing obligation with submission history status=%d want 409", status)
	}
	var approvalCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.approvals WHERE version_id=$1`, versionID).Scan(&approvalCount); err != nil {
		t.Fatal(err)
	}
	if approvalCount != 1 {
		t.Fatalf("failed amendment transaction left %d approvals, want only first", approvalCount)
	}
	status, _, _ = request(provider2, http.MethodPost, "/api/v1/amendments/"+versionID+"/withdraw", "amend-history-wrong-withdrawer", nil)
	if status != http.StatusForbidden {
		t.Fatalf("counterparty amendment withdrawal status=%d want 403", status)
	}
	status, _, _ = request(client2, http.MethodPost, "/api/v1/amendments/"+versionID+"/withdraw", "amend-history-proposer-withdraw", nil)
	if status != http.StatusOK {
		t.Fatalf("proposer amendment withdrawal status=%d", status)
	}
}

func TestPhase3PostgresStaleAmendmentParentRejected(t *testing.T) {
	ctx, pool, request := phase3PostgresHarness(t)
	client, provider, _ := phase3PostgresUsers(t, ctx, pool)
	agreement, originalVersion, _ := phase3ActiveFixture(t, ctx, pool, client, provider)
	terms := []map[string]any{{"stable_term_key": "delivery", "description": "Synthetic proposal", "acceptance_criteria": []string{"Check"}, "amount_minor": 50000}}
	status, proposal, _ := request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/amendments", "stale-parent-proposal", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement), "terms": terms})
	if status != http.StatusCreated {
		t.Fatalf("stale-parent proposal status=%d", status)
	}
	proposalID, proposalHash := proposal["id"].(string), proposal["content_hash"].(string)
	var replacementVersion string
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var nextNumber int
	if err = tx.QueryRow(ctx, `SELECT max(version_no)+1 FROM public.versions WHERE agreement_id=$1`, agreement).Scan(&nextNumber); err == nil {
		err = tx.QueryRow(ctx, `INSERT INTO public.versions(agreement_id,version_no,parent_id,change_type,author_id) VALUES($1,$2,$3,'INITIAL',$4) RETURNING id::text`, agreement, nextNumber, originalVersion, client).Scan(&replacementVersion)
	}
	if err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	const replacementHash = "cdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcd"
	tx, err = pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, `UPDATE public.versions SET state='PROPOSED',canonical_json='{"fixture":"synthetic baseline change"}'::jsonb,content_hash=decode($2,'hex'),proposed_at=now() WHERE id=$1`, replacementVersion, replacementHash)
	if err == nil {
		_, err = tx.Exec(ctx, `INSERT INTO public.approvals(agreement_id,version_id,user_id,content_hash) VALUES($1,$2,$3,decode($4,'hex')),($1,$2,$5,decode($4,'hex'))`, agreement, replacementVersion, client, replacementHash, provider)
	}
	if err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx, err = pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, `UPDATE public.versions SET state='SUPERSEDED' WHERE id=$1`, originalVersion)
	if err == nil {
		_, err = tx.Exec(ctx, `UPDATE public.versions SET state='ACTIVE' WHERE id=$1`, replacementVersion)
	}
	if err == nil {
		_, err = tx.Exec(ctx, `UPDATE public.agreements SET active_version_id=$2,revision=revision+1 WHERE id=$1`, agreement, replacementVersion)
	}
	if err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	status, _, _ = request(provider, http.MethodPost, "/api/v1/amendments/"+proposalID+"/approve", "stale-parent-approve", map[string]any{"content_hash": proposalHash, "expected_revision": phase3Revision(t, ctx, pool, agreement)})
	if status != http.StatusConflict {
		t.Fatalf("approval against stale active parent status=%d want 409", status)
	}
	var amendmentApprovals int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.approvals WHERE version_id=$1`, proposalID).Scan(&amendmentApprovals); err != nil {
		t.Fatal(err)
	}
	if amendmentApprovals != 0 {
		t.Fatalf("stale-parent rejection left %d amendment approvals", amendmentApprovals)
	}
}

func TestPhase3PostgresOverdueRiskReadIsScopedAndNonMutating(t *testing.T) {
	ctx, pool, request := phase3PostgresHarness(t)
	client, provider, outsider := phase3PostgresUsers(t, ctx, pool)
	due := time.Now().UTC().Add(-time.Second)
	agreement, version, obligation := phase3ActiveFixtureWithDue(t, ctx, pool, client, provider, &due)
	var beforeRevision int64
	var beforeObligations, beforeEvents int
	if err := pool.QueryRow(ctx, `SELECT revision FROM public.agreements WHERE id=$1`, agreement).Scan(&beforeRevision); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.obligations WHERE agreement_id=$1`, agreement).Scan(&beforeObligations); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.audit_events WHERE agreement_id=$1`, agreement).Scan(&beforeEvents); err != nil {
		t.Fatal(err)
	}
	status, response, _ := request(client, http.MethodGet, "/api/v1/agreements/"+agreement+"/obligations", "", nil)
	if status != http.StatusOK {
		t.Fatalf("member obligation list status=%d", status)
	}
	items, ok := response["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("obligation response items=%v", response["items"])
	}
	item, ok := items[0].(map[string]any)
	if !ok || item["id"] != obligation || item["version_id"] != version || item["responsible_party"] != "PROVIDER" || item["risk"] != "OVERDUE" {
		t.Fatalf("overdue obligation association/risk=%v", items[0])
	}
	status, _, _ = request(outsider, http.MethodGet, "/api/v1/agreements/"+agreement+"/obligations", "", nil)
	if status != http.StatusNotFound {
		t.Fatalf("outsider obligation read status=%d want 404", status)
	}
	var afterRevision int64
	var afterObligations, afterEvents int
	_ = pool.QueryRow(ctx, `SELECT revision FROM public.agreements WHERE id=$1`, agreement).Scan(&afterRevision)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM public.obligations WHERE agreement_id=$1`, agreement).Scan(&afterObligations)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM public.audit_events WHERE agreement_id=$1`, agreement).Scan(&afterEvents)
	if afterRevision != beforeRevision || afterObligations != beforeObligations || afterEvents != beforeEvents {
		t.Fatalf("risk read mutated data: revision %d/%d obligations %d/%d audit %d/%d", beforeRevision, afterRevision, beforeObligations, afterObligations, beforeEvents, afterEvents)
	}
}

func TestPhase3PostgresEvidenceObligationAssociationRejectsCrossAgreement(t *testing.T) {
	ctx, pool, _ := phase3PostgresHarness(t)
	clientA, providerA, _ := phase3PostgresUsers(t, ctx, pool)
	agreementA, _, obligationA := phase3ActiveFixture(t, ctx, pool, clientA, providerA)
	clientB, providerB, _ := phase3PostgresUsers(t, ctx, pool)
	_, _, obligationB := phase3ActiveFixture(t, ctx, pool, clientB, providerB)
	var evidenceA string
	if err := pool.QueryRow(ctx, `INSERT INTO public.evidence(agreement_id,obligation_id,private_object_key,original_filename,sha256,size_bytes,media_type,uploaded_by) VALUES($1,$2,'agreements/'||gen_random_uuid()::text||'/objects/'||gen_random_uuid()::text,'proof.txt',decode(repeat('ab',32),'hex'),8,'text/plain',$3) RETURNING id::text`, agreementA, obligationA, providerA).Scan(&evidenceA); err != nil {
		t.Fatalf("same-agreement evidence metadata insert failed: %v", err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO public.evidence(agreement_id,obligation_id,private_object_key,original_filename,sha256,size_bytes,media_type,uploaded_by) VALUES($1,$2,'agreements/'||gen_random_uuid()::text||'/objects/'||gen_random_uuid()::text,'proof.txt',decode(repeat('cd',32),'hex'),8,'text/plain',$3)`, agreementA, obligationB, providerA)
	_ = tx.Rollback(ctx)
	if err == nil {
		t.Fatal("cross-agreement evidence obligation association unexpectedly succeeded")
	}
	var associationCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.evidence WHERE id=$1 AND agreement_id=$2 AND obligation_id=$3`, evidenceA, agreementA, obligationA).Scan(&associationCount); err != nil {
		t.Fatal(err)
	}
	if associationCount != 1 {
		t.Fatalf("valid evidence metadata association count=%d want=1", associationCount)
	}
}

func TestPhase3PostgresActivityCursorPaginatesBoundedResults(t *testing.T) {
	ctx, pool, request := phase3PostgresHarness(t)
	client, provider, outsider := phase3PostgresUsers(t, ctx, pool)
	agreement, _, _ := phase3ActiveFixture(t, ctx, pool, client, provider)
	terms := []map[string]any{{"stable_term_key": "delivery", "description": "Synthetic delivery", "acceptance_criteria": []string{"Check"}, "amount_minor": 50000}}
	for i := 0; i < 51; i++ {
		status, proposal, _ := request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/amendments", "page-amend-create-"+strconv.Itoa(i), map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement), "terms": terms})
		if status != http.StatusCreated {
			t.Fatalf("pagination amendment %d proposal status=%d", i, status)
		}
		status, _, _ = request(client, http.MethodPost, "/api/v1/amendments/"+proposal["id"].(string)+"/withdraw", "page-amend-withdraw-"+strconv.Itoa(i), nil)
		if status != http.StatusOK {
			t.Fatalf("pagination amendment %d withdrawal status=%d", i, status)
		}
	}
	path := "/api/v1/agreements/" + agreement + "/activity?limit=1000"
	status, page, _ := request(client, http.MethodGet, path, "", nil)
	if status != http.StatusOK {
		t.Fatalf("first activity page status=%d", status)
	}
	items, ok := page["items"].([]any)
	cursor, cursorOK := page["next_cursor"].(string)
	if !ok || len(items) != 100 || !cursorOK || cursor == "" {
		t.Fatalf("first activity page size/cursor items=%d cursor=%v", len(items), page["next_cursor"])
	}
	status, nextPage, _ := request(client, http.MethodGet, path+"&cursor="+cursor, "", nil)
	if status != http.StatusOK {
		t.Fatalf("second activity page status=%d", status)
	}
	nextItems, ok := nextPage["items"].([]any)
	if !ok || len(nextItems) != 2 || nextPage["next_cursor"] != nil {
		t.Fatalf("second activity page size/cursor items=%v cursor=%v", nextPage["items"], nextPage["next_cursor"])
	}
	status, _, _ = request(outsider, http.MethodGet, path, "", nil)
	if status != http.StatusNotFound {
		t.Fatalf("outsider activity page status=%d want 404", status)
	}
}

func TestPhase3PostgresClosureRestrictionsAndConcurrentVotes(t *testing.T) {
	ctx, pool, request := phase3PostgresHarness(t)
	client, provider, outsider := phase3PostgresUsers(t, ctx, pool)
	agreement, _, obligation := phase3ActiveFixture(t, ctx, pool, client, provider)
	status, _, _ := request(outsider, http.MethodPost, "/api/v1/agreements/"+agreement+"/close", "close-outsider", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement)})
	if status != http.StatusNotFound {
		t.Fatalf("outsider closure vote status=%d want 404", status)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/close", "close-outstanding", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement)})
	if status != http.StatusConflict {
		t.Fatalf("closure with pending obligation status=%d want 409", status)
	}
	status, submission, _ := request(provider, http.MethodPost, "/api/v1/obligations/"+obligation+"/submissions", "close-submit", map[string]any{"note": "synthetic completed work"})
	if status != http.StatusCreated {
		t.Fatalf("closure fixture submission status=%d", status)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/submissions/"+submission["id"].(string)+"/review", "close-accept", map[string]any{"decision": "ACCEPTED"})
	if status != http.StatusOK {
		t.Fatalf("closure fixture acceptance status=%d", status)
	}
	status, payment, _ := request(client, http.MethodPost, "/api/v1/obligations/"+obligation+"/payments", "close-payment", map[string]any{"amount_minor": 10000, "currency": "INR", "reference": "closure restriction fixture"})
	if status != http.StatusCreated {
		t.Fatalf("closure payment fixture status=%d", status)
	}
	paymentID := payment["id"].(string)
	status, _, _ = request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/close", "close-reported-payment", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement)})
	if status != http.StatusConflict {
		t.Fatalf("closure with reported payment status=%d want 409", status)
	}
	status, _, _ = request(provider, http.MethodPost, "/api/v1/payments/"+paymentID+"/confirm", "close-dispute-payment", map[string]any{"decision": "DISPUTE"})
	if status != http.StatusOK {
		t.Fatalf("closure dispute setup status=%d", status)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/close", "close-disputed-payment", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement)})
	if status != http.StatusConflict {
		t.Fatalf("closure with disputed payment status=%d want 409", status)
	}
	correctionPath := "/api/v1/payments/" + paymentID + "/corrections"
	correctionBody := map[string]any{"amount_minor": 9000, "currency": "INR", "reference": "synthetic correction"}
	status, correction, _ := request(client, http.MethodPost, correctionPath, "close-correction", correctionBody)
	if status != http.StatusCreated {
		t.Fatalf("closure correction setup status=%d", status)
	}
	correctionID, correctionHash := correction["id"].(string), correction["content_hash"].(string)
	status, _, _ = request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/close", "close-pending-correction", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement)})
	if status != http.StatusConflict {
		t.Fatalf("closure with pending correction status=%d want 409", status)
	}
	approvalPath := "/api/v1/payments/" + correctionID + "/correction-approvals"
	approvalBody := map[string]any{"content_hash": correctionHash}
	approvalResults := make([]map[string]any, 2)
	for i, actor := range []string{client, provider} {
		status, approvalResults[i], _ = request(actor, http.MethodPost, approvalPath, []string{"close-correction-client", "close-correction-provider"}[i], approvalBody)
		if status != http.StatusOK {
			t.Fatalf("closure correction approval %d status=%d", i, status)
		}
	}
	confirmPath := "/api/v1/payments/" + correctionID + "/confirm"
	confirmBody := map[string]any{"decision": "CONFIRM"}
	status, confirmation, _ := request(provider, http.MethodPost, confirmPath, "close-confirm-correction", confirmBody)
	if status != http.StatusOK {
		t.Fatalf("closure payment confirmation setup status=%d", status)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/amendments", "close-pending-amendment", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement), "terms": []map[string]any{{"stable_term_key": "delivery", "description": "Build <script>synthetic</script>", "acceptance_criteria": []string{"Synthetic check"}, "amount_minor": 50000}}})
	if status != http.StatusCreated {
		t.Fatalf("closure amendment setup status=%d", status)
	}
	var pendingAmendment string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM public.versions WHERE agreement_id=$1 AND change_type='AMENDMENT' AND state='PROPOSED'`, agreement).Scan(&pendingAmendment); err != nil {
		t.Fatal(err)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/close", "close-open-amendment", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement)})
	if status != http.StatusConflict {
		t.Fatalf("closure with pending amendment status=%d want 409", status)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/amendments/"+pendingAmendment+"/withdraw", "close-withdraw-amendment", nil)
	if status != http.StatusOK {
		t.Fatalf("proposer withdrawal setup status=%d", status)
	}
	start := make(chan struct{})
	results := make(chan int, 2)
	concurrentRevision := phase3Revision(t, ctx, pool, agreement)
	for _, vote := range []struct{ actor, key string }{{client, "close-client"}, {provider, "close-provider"}} {
		go func(v struct{ actor, key string }) {
			<-start
			status, _, _ := request(v.actor, http.MethodPost, "/api/v1/agreements/"+agreement+"/close", v.key, map[string]any{"expected_revision": concurrentRevision})
			results <- status
		}(vote)
	}
	close(start)
	first, second := <-results, <-results
	if !((first == http.StatusOK && second == http.StatusConflict) || (first == http.StatusConflict && second == http.StatusOK)) {
		t.Fatalf("concurrent closure votes returned %d and %d, want one vote and one stale-revision conflict", first, second)
	}
	var state string
	var votes int
	if err := pool.QueryRow(ctx, `SELECT a.state,count(v.user_id) FROM public.agreements a LEFT JOIN public.closure_votes v ON v.agreement_id=a.id WHERE a.id=$1 GROUP BY a.state`, agreement).Scan(&state, &votes); err != nil {
		t.Fatal(err)
	}
	if state != "ACTIVE" || votes != 1 {
		t.Fatalf("after first concurrent vote state=%s votes=%d", state, votes)
	}
	var votedBy string
	if err := pool.QueryRow(ctx, `SELECT user_id::text FROM public.closure_votes WHERE agreement_id=$1`, agreement).Scan(&votedBy); err != nil {
		t.Fatal(err)
	}
	other := client
	if votedBy == client {
		other = provider
	}
	status, _, _ = request(votedBy, http.MethodPost, "/api/v1/agreements/"+agreement+"/close", "close-duplicate-vote", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement)})
	if status != http.StatusConflict {
		t.Fatalf("duplicate closure vote status=%d want 409", status)
	}
	status, _, _ = request(other, http.MethodPost, "/api/v1/agreements/"+agreement+"/close", "close-final-vote", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement)})
	if status != http.StatusOK {
		t.Fatalf("final closure vote status=%d", status)
	}
	if err := pool.QueryRow(ctx, `SELECT state FROM public.agreements WHERE id=$1`, agreement).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "COMPLETED" {
		t.Fatalf("bilateral closure state=%s want COMPLETED", state)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/amendments", "close-post-amend", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement), "terms": []map[string]any{{"stable_term_key": "x", "description": "x", "acceptance_criteria": []string{"x"}, "amount_minor": 1}}})
	if status != http.StatusConflict {
		t.Fatalf("post-closure amendment status=%d want 409", status)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/obligations/"+obligation+"/payments", "close-post-payment", map[string]any{"amount_minor": 1, "currency": "INR", "reference": "post-close attempt"})
	if status != http.StatusConflict {
		t.Fatalf("post-closure payment report status=%d want 409", status)
	}
	var closureEvents int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.audit_events WHERE agreement_id=$1 AND action IN ('agreement.closure_voted','agreement.closed')`, agreement).Scan(&closureEvents); err != nil {
		t.Fatal(err)
	}
	if closureEvents != 3 {
		t.Fatalf("closure audit events=%d want=3", closureEvents)
	}
	t.Run("completed agreement cannot become unsettled through a new correction", func(t *testing.T) {
		// Snapshot independently of the handlers to prove both denials and replays
		// leave the complete terminal history and idempotency ledger unchanged.
		snapshot := func() string {
			t.Helper()
			var result string
			if err := pool.QueryRow(ctx, `SELECT jsonb_build_object(
				'agreement',(SELECT to_jsonb(a) FROM public.agreements a WHERE id=$1),
				'payments',(SELECT jsonb_agg(to_jsonb(p) ORDER BY id) FROM public.payments p WHERE agreement_id=$1),
				'obligations',(SELECT jsonb_agg(to_jsonb(o) ORDER BY id) FROM public.obligations o WHERE agreement_id=$1),
				'submissions',(SELECT jsonb_agg(to_jsonb(s) ORDER BY id) FROM public.submissions s WHERE agreement_id=$1),
				'votes',(SELECT jsonb_agg(to_jsonb(v) ORDER BY version_id,user_id) FROM public.closure_votes v WHERE agreement_id=$1),
				'approvals',(SELECT jsonb_agg(to_jsonb(c) ORDER BY payment_id,user_id) FROM public.correction_approvals c WHERE agreement_id=$1),
				'audit',(SELECT jsonb_agg(to_jsonb(e) ORDER BY sequence_no) FROM public.audit_events e WHERE agreement_id=$1),
				'evidence',(SELECT jsonb_agg(to_jsonb(e) ORDER BY id) FROM public.evidence e WHERE agreement_id=$1),
				'idempotency',(SELECT jsonb_agg(to_jsonb(k) ORDER BY actor_id,operation,key) FROM public.idempotency_keys k WHERE actor_id IN ($2,$3,$4)))::text`, agreement, client, provider, outsider).Scan(&result); err != nil {
				t.Fatal(err)
			}
			return result
		}
		before := snapshot()
		for _, attempt := range []struct {
			actor, key string
			want       int
		}{{client, "close-post-correction", 409}, {provider, "close-post-correction-provider", 409}, {outsider, "close-post-correction-outsider", 404}} {
			status, _, _ := request(attempt.actor, http.MethodPost, correctionPath, attempt.key, map[string]any{"amount_minor": 1, "currency": "INR", "reference": "post-close attempt"})
			if status != attempt.want {
				t.Fatalf("post-closure correction HTTP %d, want %d", status, attempt.want)
			}
		}
		for _, replay := range []struct {
			actor, path, key string
			body             map[string]any
			result           map[string]any
			want             int
		}{
			{client, correctionPath, "close-correction", correctionBody, correction, 201},
			{client, approvalPath, "close-correction-client", approvalBody, approvalResults[0], 200},
			{provider, approvalPath, "close-correction-provider", approvalBody, approvalResults[1], 200},
			{provider, confirmPath, "close-confirm-correction", confirmBody, confirmation, 200},
		} {
			status, result, _ := request(replay.actor, http.MethodPost, replay.path, replay.key, replay.body)
			if status != replay.want || !reflect.DeepEqual(result, replay.result) {
				t.Fatalf("historical idempotent replay HTTP %d, result=%v; want %d, %v", status, result, replay.want, replay.result)
			}
		}
		status, _, _ := request(client, http.MethodPost, correctionPath, "close-correction", map[string]any{"amount_minor": 1, "currency": "INR"})
		if status != http.StatusConflict {
			t.Fatalf("changed correction replay HTTP %d want 409", status)
		}
		if after := snapshot(); after != before {
			t.Fatal("rejected correction or historical replay changed persisted terminal history")
		}
		t.Log("CLIENT and PROVIDER corrections 409, outsider 404; exact historical replays preserved; independent terminal history snapshot unchanged")
	})
}

func TestPhase3PostgresConcurrentFinalClosureAndCorrectionCreation(t *testing.T) {
	for _, role := range []string{"CLIENT", "PROVIDER"} {
		t.Run(role, func(t *testing.T) {
			ctx, pool, request := phase3PostgresHarness(t)
			client, provider, _ := phase3PostgresUsers(t, ctx, pool)
			agreement, obligation, original := phase3DisputedPaymentFixture(t, ctx, pool, request, client, provider)
			correctionActor := client
			if role == "PROVIDER" {
				correctionActor = provider
			}
			correctionPath := "/api/v1/payments/" + original + "/corrections"
			code, correction, _ := request(correctionActor, http.MethodPost, correctionPath, "race-initial-correction", map[string]any{"amount_minor": 9000, "currency": "INR"})
			if code != http.StatusCreated {
				t.Fatalf("initial %s correction HTTP %d", role, code)
			}
			settle := func(correction map[string]any, key string) {
				t.Helper()
				id := correction["id"].(string)
				for i, actor := range []string{client, provider} {
					status, _, _ := request(actor, http.MethodPost, "/api/v1/payments/"+id+"/correction-approvals", key+"-approve-"+strconv.Itoa(i), map[string]any{"content_hash": correction["content_hash"]})
					if status != http.StatusOK {
						t.Fatalf("settlement approval HTTP %d", status)
					}
				}
				status, _, _ := request(provider, http.MethodPost, "/api/v1/payments/"+id+"/confirm", key+"-confirm", map[string]any{"decision": "CONFIRM"})
				if status != http.StatusOK {
					t.Fatalf("settlement confirmation HTTP %d", status)
				}
			}
			settle(correction, "race-initial")
			closePath := "/api/v1/agreements/" + agreement + "/close"
			code, _, _ = request(client, http.MethodPost, closePath, "race-first-vote", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement)})
			if code != http.StatusOK {
				t.Fatalf("first closure vote HTTP %d", code)
			}
			revision := phase3Revision(t, ctx, pool, agreement)
			type correctionResult struct {
				status int
				body   map[string]any
			}
			start := make(chan struct{})
			closure := make(chan int, 1)
			correctionCreated := make(chan correctionResult, 1)
			go func() {
				<-start
				status, _, _ := request(provider, http.MethodPost, closePath, "race-final-vote", map[string]any{"expected_revision": revision})
				closure <- status
			}()
			go func() {
				<-start
				status, body, _ := request(correctionActor, http.MethodPost, correctionPath, "race-new-correction", map[string]any{"amount_minor": 1, "currency": "INR"})
				correctionCreated <- correctionResult{status, body}
			}()
			close(start)
			closureStatus, created := <-closure, <-correctionCreated
			var state string
			var pending, corrections, votes, events int
			if err := pool.QueryRow(ctx, `SELECT a.state,(SELECT count(*) FROM public.payments WHERE obligation_id=$2 AND state='PENDING_CORRECTION_APPROVAL'),(SELECT count(*) FROM public.payments WHERE replacement_of_payment_id=$3),(SELECT count(*) FROM public.closure_votes WHERE agreement_id=a.id),(SELECT count(*) FROM public.audit_events WHERE agreement_id=a.id AND action='payment.correction_proposed') FROM public.agreements a WHERE id=$1`, agreement, obligation, original).Scan(&state, &pending, &corrections, &votes, &events); err != nil {
				t.Fatal(err)
			}
			switch {
			case closureStatus == http.StatusOK && created.status == http.StatusConflict:
				if state != "COMPLETED" || pending != 0 || corrections != 1 || votes != 2 || events != 1 {
					t.Fatalf("closure winner left state=%s pending=%d corrections=%d votes=%d events=%d", state, pending, corrections, votes, events)
				}
			case closureStatus == http.StatusConflict && created.status == http.StatusCreated:
				if state != "ACTIVE" || pending != 1 || corrections != 2 || votes != 1 || events != 2 {
					t.Fatalf("correction winner left state=%s pending=%d corrections=%d votes=%d events=%d", state, pending, corrections, votes, events)
				}
				settle(created.body, "race-new")
				code, _, _ = request(provider, http.MethodPost, closePath, "race-final-retry", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement)})
				if code != http.StatusOK {
					t.Fatalf("closure after settlement HTTP %d", code)
				}
			default:
				t.Fatalf("inconsistent race outcomes closure=%d correction=%d", closureStatus, created.status)
			}
			if err := pool.QueryRow(ctx, `SELECT a.state,(SELECT count(*) FROM public.payments WHERE agreement_id=a.id AND state IN ('REPORTED','PENDING_CORRECTION_APPROVAL')) FROM public.agreements a WHERE id=$1`, agreement).Scan(&state, &pending); err != nil || state != "COMPLETED" || pending != 0 {
				t.Fatalf("final agreement state=%s unsettled=%d err=%v", state, pending, err)
			}
			t.Logf("concurrent final closure HTTP %d, %s correction HTTP %d; persisted terminal agreement settled", closureStatus, role, created.status)
		})
	}
}

func phase3DisputedPaymentFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool, request phase3PGRequest, client, provider string) (agreement, obligation, original string) {
	t.Helper()
	agreement, _, obligation = phase3ActiveFixture(t, ctx, pool, client, provider)
	status, submission, _ := request(provider, http.MethodPost, "/api/v1/obligations/"+obligation+"/submissions", "settlement-submit", map[string]any{"note": "synthetic work"})
	if status != http.StatusCreated {
		t.Fatalf("settlement submission HTTP %d", status)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/submissions/"+submission["id"].(string)+"/review", "settlement-accept", map[string]any{"decision": "ACCEPTED"})
	if status != http.StatusOK {
		t.Fatalf("settlement acceptance HTTP %d", status)
	}
	status, payment, _ := request(client, http.MethodPost, "/api/v1/obligations/"+obligation+"/payments", "settlement-report", map[string]any{"amount_minor": 10000, "currency": "INR"})
	if status != http.StatusCreated {
		t.Fatalf("settlement report HTTP %d", status)
	}
	original = payment["id"].(string)
	status, _, _ = request(provider, http.MethodPost, "/api/v1/payments/"+original+"/confirm", "settlement-dispute", map[string]any{"decision": "DISPUTE"})
	if status != http.StatusOK {
		t.Fatalf("settlement dispute HTTP %d", status)
	}
	return
}

func TestPhase3PostgresTerminalExecutionRejectsLegacyUnsettledRecords(t *testing.T) {
	ctx, pool, request := phase3PostgresHarness(t)
	client, provider, outsider := phase3PostgresUsers(t, ctx, pool)
	agreement, obligation, original := phase3DisputedPaymentFixture(t, ctx, pool, request, client, provider)
	status, correction, _ := request(provider, http.MethodPost, "/api/v1/payments/"+original+"/corrections", "legacy-correction", map[string]any{"amount_minor": 5000, "currency": "INR"})
	if status != http.StatusCreated {
		t.Fatalf("legacy correction setup HTTP %d", status)
	}
	status, reported, _ := request(client, http.MethodPost, "/api/v1/obligations/"+obligation+"/payments", "legacy-reported", map[string]any{"amount_minor": 1000, "currency": "INR"})
	if status != http.StatusCreated {
		t.Fatalf("legacy reported payment setup HTTP %d", status)
	}
	status, amendment, _ := request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/amendments", "legacy-amendment", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement), "terms": []map[string]any{{"stable_term_key": "delivery", "description": "Build <script>synthetic</script>", "acceptance_criteria": []string{"Synthetic check"}, "amount_minor": 50000}}})
	if status != http.StatusCreated {
		t.Fatalf("legacy amendment setup HTTP %d", status)
	}
	// Deliberately model historically inconsistent stored data on the isolated
	// owner fixture. The application never receives a way to reopen it.
	if _, err := pool.Exec(ctx, `UPDATE public.agreements SET state='COMPLETED' WHERE id=$1`, agreement); err != nil {
		t.Fatal(err)
	}
	var beforeEvents int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.audit_events WHERE agreement_id=$1`, agreement).Scan(&beforeEvents); err != nil {
		t.Fatal(err)
	}
	for _, attempt := range []struct {
		actor, path, key string
		body             any
		want             int
	}{
		{client, "/payments/" + correction["id"].(string) + "/correction-approvals", "legacy-client-approve", map[string]any{"content_hash": correction["content_hash"]}, 409},
		{provider, "/payments/" + correction["id"].(string) + "/correction-approvals", "legacy-provider-approve", map[string]any{"content_hash": correction["content_hash"]}, 409},
		{provider, "/payments/" + reported["id"].(string) + "/confirm", "legacy-provider-confirm", map[string]any{"decision": "CONFIRM"}, 409},
		{provider, "/payments/" + reported["id"].(string) + "/confirm", "legacy-provider-dispute", map[string]any{"decision": "DISPUTE"}, 409},
		{client, "/amendments/" + amendment["id"].(string) + "/withdraw", "legacy-amend-withdraw", nil, 409},
		{outsider, "/payments/" + correction["id"].(string) + "/correction-approvals", "legacy-outsider-approve", map[string]any{"content_hash": correction["content_hash"]}, 404},
		{outsider, "/payments/" + reported["id"].(string) + "/confirm", "legacy-outsider-confirm", map[string]any{"decision": "CONFIRM"}, 404},
	} {
		status, _, _ := request(attempt.actor, http.MethodPost, "/api/v1"+attempt.path, attempt.key, attempt.body)
		if status != attempt.want {
			t.Fatalf("%s HTTP %d want %d", attempt.key, status, attempt.want)
		}
	}
	var correctionState, paymentState, amendmentState string
	var approvals, events, idempotencyKeys int
	if err := pool.QueryRow(ctx, `SELECT (SELECT state FROM public.payments WHERE id=$2),(SELECT state FROM public.payments WHERE id=$3),(SELECT state FROM public.versions WHERE id=$4),(SELECT count(*) FROM public.correction_approvals WHERE payment_id=$2),(SELECT count(*) FROM public.audit_events WHERE agreement_id=$1),(SELECT count(*) FROM public.idempotency_keys WHERE actor_id IN ($5,$6,$7) AND key IN ('legacy-client-approve','legacy-provider-approve','legacy-provider-confirm','legacy-provider-dispute','legacy-amend-withdraw','legacy-outsider-approve','legacy-outsider-confirm'))`, agreement, correction["id"], reported["id"], amendment["id"], client, provider, outsider).Scan(&correctionState, &paymentState, &amendmentState, &approvals, &events, &idempotencyKeys); err != nil {
		t.Fatal(err)
	}
	if correctionState != "PENDING_CORRECTION_APPROVAL" || paymentState != "REPORTED" || amendmentState != "PROPOSED" || approvals != 0 || events != beforeEvents || idempotencyKeys != 0 {
		t.Fatalf("rejected terminal execution changed persisted state: correction=%s payment=%s amendment=%s approvals=%d events=%d keys=%d", correctionState, paymentState, amendmentState, approvals, events, idempotencyKeys)
	}
	t.Log("legacy terminal correction approvals, confirmation, dispute and amendment withdrawal HTTP 409; outsider HTTP 404; persisted state and audit unchanged")
}

func TestPhase3PostgresConcurrentPaymentConfirmationsRespectObligationCap(t *testing.T) {
	ctx, pool, request := phase3PostgresHarness(t)
	client, provider, _ := phase3PostgresUsers(t, ctx, pool)
	agreement, _, obligation := phase3ActiveFixture(t, ctx, pool, client, provider)
	status, submission, _ := request(provider, http.MethodPost, "/api/v1/obligations/"+obligation+"/submissions", "cap-submit", map[string]any{"note": "synthetic work"})
	if status != http.StatusCreated {
		t.Fatalf("cap fixture submission status=%d", status)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/submissions/"+submission["id"].(string)+"/review", "cap-accept", map[string]any{"decision": "ACCEPTED"})
	if status != http.StatusOK {
		t.Fatalf("cap fixture acceptance status=%d", status)
	}
	paymentIDs := make([]string, 2)
	for i, key := range []string{"cap-payment-a", "cap-payment-b"} {
		status, payment, _ := request(client, http.MethodPost, "/api/v1/obligations/"+obligation+"/payments", key, map[string]any{"amount_minor": 30000, "currency": "INR", "reference": key})
		if status != http.StatusCreated {
			t.Fatalf("payment report %d status=%d response=%v", i, status, payment)
		}
		paymentIDs[i] = payment["id"].(string)
	}
	start := make(chan struct{})
	results := make(chan int, 2)
	for i, paymentID := range paymentIDs {
		go func(i int, id string) {
			<-start
			status, _, _ := request(provider, http.MethodPost, "/api/v1/payments/"+id+"/confirm", []string{"cap-confirm-a", "cap-confirm-b"}[i], map[string]any{"decision": "CONFIRM"})
			results <- status
		}(i, paymentID)
	}
	close(start)
	first, second := <-results, <-results
	if !((first == http.StatusOK && second == http.StatusConflict) || (first == http.StatusConflict && second == http.StatusOK)) {
		t.Fatalf("concurrent confirmation statuses=%d,%d; want one confirmation and one cap conflict", first, second)
	}
	var confirmed int64
	var confirmedCount, reportedCount, eventCount int
	if err := pool.QueryRow(ctx, `SELECT COALESCE(sum(amount_minor) FILTER (WHERE state='CONFIRMED'),0),count(*) FILTER (WHERE state='CONFIRMED'),count(*) FILTER (WHERE state='REPORTED') FROM public.payments WHERE obligation_id=$1`, obligation).Scan(&confirmed, &confirmedCount, &reportedCount); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.audit_events WHERE agreement_id=$1 AND action='payment.confirmed'`, agreement).Scan(&eventCount); err != nil {
		t.Fatal(err)
	}
	if confirmed != 30000 || confirmedCount != 1 || reportedCount != 1 || eventCount != 1 {
		t.Fatalf("post-race state confirmedMinor=%d confirmed=%d reported=%d confirmationEvents=%d", confirmed, confirmedCount, reportedCount, eventCount)
	}
}

func TestPhase3PostgresPaymentConfirmationRollsBackWithAuditFailure(t *testing.T) {
	ctx, pool, request := phase3PostgresHarness(t)
	client, provider, _ := phase3PostgresUsers(t, ctx, pool)
	agreement, _, obligation := phase3ActiveFixture(t, ctx, pool, client, provider)
	status, submission, _ := request(provider, http.MethodPost, "/api/v1/obligations/"+obligation+"/submissions", "rollback-submit", map[string]any{"note": "synthetic work"})
	if status != http.StatusCreated {
		t.Fatalf("rollback fixture submission status=%d", status)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/submissions/"+submission["id"].(string)+"/review", "rollback-accept", map[string]any{"decision": "ACCEPTED"})
	if status != http.StatusOK {
		t.Fatalf("rollback fixture acceptance status=%d", status)
	}
	status, payment, _ := request(client, http.MethodPost, "/api/v1/obligations/"+obligation+"/payments", "rollback-payment", map[string]any{"amount_minor": 1000, "currency": "INR", "reference": "rollback fixture"})
	if status != http.StatusCreated {
		t.Fatalf("rollback payment fixture status=%d", status)
	}
	paymentID := payment["id"].(string)
	_, err := pool.Exec(ctx, `CREATE FUNCTION public.test_phase3_fail_payment_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.action='payment.confirmed' THEN RAISE EXCEPTION 'synthetic forced audit failure'; END IF; RETURN NEW; END $$`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `CREATE TRIGGER test_phase3_fail_payment_audit BEFORE INSERT ON public.audit_events FOR EACH ROW EXECUTE FUNCTION public.test_phase3_fail_payment_audit()`)
	if err != nil {
		_, _ = pool.Exec(ctx, `DROP FUNCTION public.test_phase3_fail_payment_audit()`)
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DROP TRIGGER IF EXISTS test_phase3_fail_payment_audit ON public.audit_events`)
		_, _ = pool.Exec(context.Background(), `DROP FUNCTION IF EXISTS public.test_phase3_fail_payment_audit()`)
	})
	status, _, _ = request(provider, http.MethodPost, "/api/v1/payments/"+paymentID+"/confirm", "rollback-confirm", map[string]any{"decision": "CONFIRM"})
	if status != http.StatusInternalServerError {
		t.Fatalf("forced audit failure confirmation status=%d want 500", status)
	}
	var state string
	var confirmEvents int
	if err := pool.QueryRow(ctx, `SELECT state FROM public.payments WHERE id=$1`, paymentID).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.audit_events WHERE agreement_id=$1 AND action='payment.confirmed'`, agreement).Scan(&confirmEvents); err != nil {
		t.Fatal(err)
	}
	if state != "REPORTED" || confirmEvents != 0 {
		t.Fatalf("failed financial transaction persisted payment=%s confirmationEvents=%d", state, confirmEvents)
	}
}

func TestPhase3PostgresConcurrentAmendmentAndClosureAreAtomic(t *testing.T) {
	ctx, pool, request := phase3PostgresHarness(t)
	client, provider, _ := phase3PostgresUsers(t, ctx, pool)
	agreement, _, obligation := phase3ActiveFixture(t, ctx, pool, client, provider)
	status, submission, _ := request(provider, http.MethodPost, "/api/v1/obligations/"+obligation+"/submissions", "amend-close-submit", map[string]any{"note": "synthetic completed work"})
	if status != http.StatusCreated {
		t.Fatalf("amend/close fixture submission status=%d", status)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/submissions/"+submission["id"].(string)+"/review", "amend-close-accept", map[string]any{"decision": "ACCEPTED"})
	if status != http.StatusOK {
		t.Fatalf("amend/close fixture acceptance status=%d", status)
	}
	revision := phase3Revision(t, ctx, pool, agreement)
	terms := []map[string]any{{"stable_term_key": "delivery", "description": "Build <script>synthetic</script>", "acceptance_criteria": []string{"Synthetic check"}, "amount_minor": 50000}}
	start := make(chan struct{})
	type result struct {
		operation string
		status    int
		actor     string
		body      map[string]any
	}
	results := make(chan result, 2)
	go func() {
		<-start
		code, body, _ := request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/amendments", "race-amendment", map[string]any{"expected_revision": revision, "terms": terms})
		results <- result{operation: "amendment", status: code, actor: client, body: body}
	}()
	go func() {
		<-start
		code, body, _ := request(provider, http.MethodPost, "/api/v1/agreements/"+agreement+"/close", "race-closure", map[string]any{"expected_revision": revision})
		results <- result{operation: "closure", status: code, actor: provider, body: body}
	}()
	close(start)
	first, second := <-results, <-results
	byOperation := map[string]result{first.operation: first, second.operation: second}
	if byOperation["amendment"].status == http.StatusCreated {
		if byOperation["closure"].status != http.StatusConflict {
			t.Fatalf("amendment won race but closure returned %d", byOperation["closure"].status)
		}
		status, _, _ = request(client, http.MethodPost, "/api/v1/amendments/"+byOperation["amendment"].body["id"].(string)+"/withdraw", "race-amendment-withdraw", nil)
		if status != http.StatusOK {
			t.Fatalf("race amendment cleanup withdrawal status=%d", status)
		}
	} else if byOperation["amendment"].status == http.StatusConflict {
		if byOperation["closure"].status != http.StatusOK {
			t.Fatalf("closure won race but first vote returned %d", byOperation["closure"].status)
		}
	} else {
		t.Fatalf("unexpected race results amendment=%d closure=%d", byOperation["amendment"].status, byOperation["closure"].status)
	}
	var state string
	var openAmendments, votes int
	if err := pool.QueryRow(ctx, `SELECT state FROM public.agreements WHERE id=$1`, agreement).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.versions WHERE agreement_id=$1 AND change_type='AMENDMENT' AND state IN ('DRAFT','PROPOSED')`, agreement).Scan(&openAmendments); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.closure_votes WHERE agreement_id=$1`, agreement).Scan(&votes); err != nil {
		t.Fatal(err)
	}
	if state != "ACTIVE" || openAmendments != 0 || (votes != 0 && votes != 1) {
		t.Fatalf("race left partial state agreement=%s openAmendments=%d votes=%d", state, openAmendments, votes)
	}
	if votes == 0 {
		status, _, _ = request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/close", "race-close-client", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement)})
		if status != http.StatusOK {
			t.Fatalf("closure after amendment race client vote status=%d", status)
		}
		votes = 1
	}
	var firstVoter string
	if err := pool.QueryRow(ctx, `SELECT user_id::text FROM public.closure_votes WHERE agreement_id=$1`, agreement).Scan(&firstVoter); err != nil {
		t.Fatal(err)
	}
	secondVoter := client
	if firstVoter == client {
		secondVoter = provider
	}
	status, _, _ = request(secondVoter, http.MethodPost, "/api/v1/agreements/"+agreement+"/close", "race-close-final", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement)})
	if status != http.StatusOK {
		t.Fatalf("closure after amendment race final vote status=%d", status)
	}
	if err := pool.QueryRow(ctx, `SELECT state FROM public.agreements WHERE id=$1`, agreement).Scan(&state); err != nil || state != "COMPLETED" {
		t.Fatalf("race follow-up did not complete agreement: state=%s err=%v", state, err)
	}
}

func TestPhase3PostgresConcurrentClosureAndPaymentConfirmation(t *testing.T) {
	ctx, pool, request := phase3PostgresHarness(t)
	client, provider, _ := phase3PostgresUsers(t, ctx, pool)
	agreement, _, obligation := phase3ActiveFixture(t, ctx, pool, client, provider)
	status, submission, _ := request(provider, http.MethodPost, "/api/v1/obligations/"+obligation+"/submissions", "finance-close-submit", map[string]any{"note": "synthetic completed work"})
	if status != http.StatusCreated {
		t.Fatalf("finance/close fixture submission status=%d", status)
	}
	status, _, _ = request(client, http.MethodPost, "/api/v1/submissions/"+submission["id"].(string)+"/review", "finance-close-accept", map[string]any{"decision": "ACCEPTED"})
	if status != http.StatusOK {
		t.Fatalf("finance/close fixture acceptance status=%d", status)
	}
	status, payment, _ := request(client, http.MethodPost, "/api/v1/obligations/"+obligation+"/payments", "finance-close-payment", map[string]any{"amount_minor": 10000, "currency": "INR", "reference": "concurrent synthetic payment"})
	if status != http.StatusCreated {
		t.Fatalf("finance/close fixture payment status=%d", status)
	}
	paymentID := payment["id"].(string)
	start := make(chan struct{})
	type result struct {
		operation string
		status    int
	}
	results := make(chan result, 2)
	revision := phase3Revision(t, ctx, pool, agreement)
	go func() {
		<-start
		code, _, _ := request(provider, http.MethodPost, "/api/v1/payments/"+paymentID+"/confirm", "finance-close-confirm", map[string]any{"decision": "CONFIRM"})
		results <- result{operation: "payment", status: code}
	}()
	go func() {
		<-start
		code, _, _ := request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/close", "finance-close-vote", map[string]any{"expected_revision": revision})
		results <- result{operation: "closure", status: code}
	}()
	close(start)
	first, second := <-results, <-results
	byOperation := map[string]int{first.operation: first.status, second.operation: second.status}
	if byOperation["payment"] != http.StatusOK || (byOperation["closure"] != http.StatusOK && byOperation["closure"] != http.StatusConflict) {
		t.Fatalf("concurrent payment/closure statuses payment=%d closure=%d", byOperation["payment"], byOperation["closure"])
	}
	var paymentState, agreementState string
	var votes int
	if err := pool.QueryRow(ctx, `SELECT state FROM public.payments WHERE id=$1`, paymentID).Scan(&paymentState); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT state FROM public.agreements WHERE id=$1`, agreement).Scan(&agreementState); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.closure_votes WHERE agreement_id=$1`, agreement).Scan(&votes); err != nil {
		t.Fatal(err)
	}
	if paymentState != "CONFIRMED" || agreementState != "ACTIVE" || (votes != 0 && votes != 1) {
		t.Fatalf("race state payment=%s agreement=%s votes=%d", paymentState, agreementState, votes)
	}
	if votes == 0 {
		status, _, _ = request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/close", "finance-close-retry", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement)})
		if status != http.StatusOK {
			t.Fatalf("closure retry after financial race status=%d", status)
		}
	}
	status, _, _ = request(provider, http.MethodPost, "/api/v1/agreements/"+agreement+"/close", "finance-close-final", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement)})
	if status != http.StatusOK {
		t.Fatalf("closure final vote after financial race status=%d", status)
	}
	if err := pool.QueryRow(ctx, `SELECT state FROM public.agreements WHERE id=$1`, agreement).Scan(&agreementState); err != nil || agreementState != "COMPLETED" {
		t.Fatalf("agreement did not close after settled payment: state=%s err=%v", agreementState, err)
	}
}

func TestPhase3PostgresConcurrentRevisionReviewAndResubmission(t *testing.T) {
	ctx, pool, request := phase3PostgresHarness(t)
	client, provider, _ := phase3PostgresUsers(t, ctx, pool)
	agreement, _, obligation := phase3ActiveFixture(t, ctx, pool, client, provider)
	status, submission, _ := request(provider, http.MethodPost, "/api/v1/obligations/"+obligation+"/submissions", "race-review-first-submission", map[string]any{"note": "synthetic first delivery"})
	if status != http.StatusCreated {
		t.Fatalf("first submission status=%d", status)
	}
	submissionID := submission["id"].(string)
	start := make(chan struct{})
	type result struct {
		operation string
		status    int
		body      map[string]any
	}
	results := make(chan result, 2)
	go func() {
		<-start
		code, body, _ := request(client, http.MethodPost, "/api/v1/submissions/"+submissionID+"/review", "race-review-request", map[string]any{"decision": "REVISION_REQUESTED", "reason": "Synthetic revision requested"})
		results <- result{operation: "review", status: code, body: body}
	}()
	go func() {
		<-start
		code, body, _ := request(provider, http.MethodPost, "/api/v1/obligations/"+obligation+"/submissions", "race-review-resubmission", map[string]any{"note": "synthetic revised delivery"})
		results <- result{operation: "submission", status: code, body: body}
	}()
	close(start)
	first, second := <-results, <-results
	byOperation := map[string]result{first.operation: first, second.operation: second}
	if byOperation["review"].status != http.StatusOK || (byOperation["submission"].status != http.StatusConflict && byOperation["submission"].status != http.StatusCreated) {
		t.Fatalf("concurrent review/resubmission statuses review=%d submission=%d", byOperation["review"].status, byOperation["submission"].status)
	}
	var obligationState string
	var submissionCount, reviewEvents, createdEvents int
	if err := pool.QueryRow(ctx, `SELECT state,(SELECT count(*) FROM public.submissions WHERE obligation_id=$1) FROM public.obligations WHERE id=$1`, obligation).Scan(&obligationState, &submissionCount); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE action='submission.reviewed'),count(*) FILTER (WHERE action='submission.created') FROM public.audit_events WHERE agreement_id=$1`, agreement).Scan(&reviewEvents, &createdEvents); err != nil {
		t.Fatal(err)
	}
	wantState, wantCount := "REVISION_REQUESTED", 1
	if byOperation["submission"].status == http.StatusCreated {
		wantState, wantCount = "SUBMITTED", 2
	}
	if obligationState != wantState || submissionCount != wantCount || reviewEvents != 1 || createdEvents != wantCount {
		t.Fatalf("post-race submission state=%s count=%d reviewEvents=%d createdEvents=%d", obligationState, submissionCount, reviewEvents, createdEvents)
	}
}
