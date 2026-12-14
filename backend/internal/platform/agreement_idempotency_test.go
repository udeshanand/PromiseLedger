package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/promiseledger/promiseledger/backend/internal/config"
	"github.com/promiseledger/promiseledger/backend/internal/database"
)

func TestAgreementIdempotencyThroughHTTPOnIsolatedPostgres(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	if err := database.ValidateTestDatabaseURL(url); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := database.RunMigrations(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var actorA, actorB string
	for _, actor := range []*string{&actorA, &actorB} {
		if err := pool.QueryRow(ctx, `SELECT gen_random_uuid()::text`).Scan(actor); err != nil {
			t.Fatal(err)
		}
	}
	secret := "fixture-only-idempotency-secret-123456789"
	cfg := config.Config{JWTIssuer: "https://fixture.invalid/auth/v1", JWKSURL: "https://fixture.invalid/jwks", JWTAudience: "authenticated", JWTAlgorithms: []string{"HS256"}, JWTHS256Secret: secret, RequestTimeoutSec: 10, BodyLimitBytes: 4096, InvitationTokenSecret: strings.Repeat("ab", 32), SupabaseURL: "https://fixture.invalid", SupabasePublishableKey: "fixture-public"}
	start := func() *httptest.Server {
		s := NewServer(cfg, applicationTestPool(t, pool), nil)
		s.authClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			body := `{"id":"` + actorB + `","email":"invitee@example.test","email_confirmed_at":"2026-11-30T00:00:00Z"}`
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
		})}
		return httptest.NewServer(s.Handler())
	}
	server := start()
	defer func() { server.Close() }()
	sign := func(actor string) string {
		claims := jwt.MapClaims{"iss": cfg.JWTIssuer, "aud": cfg.JWTAudience, "sub": actor, "exp": time.Now().Add(time.Minute).Unix()}
		if actor == actorB {
			claims["email"] = "invitee@example.test"
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signed, err := token.SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		return signed
	}
	request := func(actor, key, title string) (int, map[string]any) {
		body, _ := json.Marshal(map[string]string{"title": title, "party": "CLIENT"})
		req, err := http.NewRequest(http.MethodPost, server.URL+"/api/v1/agreements", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+sign(actor))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		var result map[string]any
		if err := json.Unmarshal(data, &result); err != nil {
			t.Fatalf("HTTP %d: invalid JSON: %v", resp.StatusCode, err)
		}
		return resp.StatusCode, result
	}
	const key = "phase2-http-replay-key-0001"
	firstStatus, first := request(actorA, key, "Synthetic replay test")
	if firstStatus != 201 {
		t.Fatalf("initial status %d: %v", firstStatus, first)
	}
	id, ok := first["id"].(string)
	if !ok {
		t.Fatal("initial response lacked agreement ID")
	}
	replayStatus, replay := request(actorA, key, "Synthetic replay test")
	if replayStatus != 201 || !reflect.DeepEqual(first, replay) {
		t.Fatalf("replay status %d: %v", replayStatus, replay)
	}
	conflictStatus, _ := request(actorA, key, "Changed synthetic payload")
	if conflictStatus != 409 {
		t.Fatalf("different payload status %d", conflictStatus)
	}
	var agreements, memberships, events int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM public.agreements WHERE id=$1),(SELECT count(*) FROM public.memberships WHERE agreement_id=$1),(SELECT count(*) FROM public.audit_events WHERE agreement_id=$1)`, id).Scan(&agreements, &memberships, &events); err != nil {
		t.Fatal(err)
	}
	if agreements != 1 || memberships != 1 || events != 1 {
		t.Fatalf("duplicate side effects: agreements=%d memberships=%d events=%d", agreements, memberships, events)
	}
	server.Close()
	server = start()
	restartStatus, restartReplay := request(actorA, key, "Synthetic replay test")
	if restartStatus != 201 || !reflect.DeepEqual(first, restartReplay) {
		t.Fatalf("restart replay status %d: %v", restartStatus, restartReplay)
	}
	otherStatus, other := request(actorB, key, "Synthetic replay test")
	if otherStatus != 201 || other["id"] == id {
		t.Fatalf("actor scope status %d: %v", otherStatus, other)
	}
	inviteRequest := func(actor, key, email string) (int, map[string]any) {
		body, _ := json.Marshal(map[string]string{"email": email, "party": "PROVIDER"})
		req, err := http.NewRequest(http.MethodPost, server.URL+"/api/v1/agreements/"+id+"/invites", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+sign(actor))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var value map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&value); err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, value
	}
	const inviteKey = key // Same actor/key is valid for a different operation.
	inviteStatus, invite := inviteRequest(actorA, inviteKey, "invitee@example.test")
	if inviteStatus != 201 || invite["token"] == nil {
		t.Fatalf("invite status %d: %v", inviteStatus, invite)
	}
	inviteReplayStatus, inviteReplay := inviteRequest(actorA, inviteKey, "invitee@example.test")
	if inviteReplayStatus != 201 || !reflect.DeepEqual(invite, inviteReplay) {
		t.Fatalf("invite replay status %d: %v", inviteReplayStatus, inviteReplay)
	}
	inviteConflictStatus, _ := inviteRequest(actorA, inviteKey, "changed@example.test")
	if inviteConflictStatus != 409 {
		t.Fatalf("invite conflict status %d", inviteConflictStatus)
	}
	inviteOtherStatus, _ := inviteRequest("f9c5cb9d-54f4-4c63-8a43-d8f9e7cc5d53", inviteKey, "invitee@example.test")
	if inviteOtherStatus != 404 {
		t.Fatalf("unrelated invite status %d", inviteOtherStatus)
	}
	var inviteCount int
	var metadata string
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.invitations WHERE agreement_id=$1`, id).Scan(&inviteCount); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT sanitized_response_metadata::text FROM public.idempotency_keys WHERE actor_id=$1 AND operation=$2 AND key=$3`, actorA, "invitation.create:"+id, inviteKey).Scan(&metadata); err != nil {
		t.Fatal(err)
	}
	if inviteCount != 1 || strings.Contains(metadata, invite["token"].(string)) {
		t.Fatal("invite replay duplicated a row or persisted its token")
	}
	const concurrentKey = "phase2-concurrent-key-0001"
	var wg sync.WaitGroup
	results := make(chan map[string]any, 2)
	statuses := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			status, value := request(actorA, concurrentKey, "Synthetic concurrent test")
			statuses <- status
			results <- value
		}()
	}
	wg.Wait()
	close(statuses)
	close(results)
	for status := range statuses {
		if status != 201 {
			t.Fatalf("concurrent status %d", status)
		}
	}
	var concurrentID string
	for value := range results {
		got, ok := value["id"].(string)
		if !ok {
			t.Fatal("concurrent response lacked ID")
		}
		if concurrentID != "" && got != concurrentID {
			t.Fatal("concurrent requests created different agreements")
		}
		concurrentID = got
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.audit_events WHERE agreement_id=$1`, concurrentID).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events != 1 {
		t.Fatalf("concurrent side effects: %d audit events", events)
	}
	postJSON := func(actor, path, key string, payload any) (int, map[string]any) {
		body, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequest(http.MethodPost, server.URL+path, bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+sign(actor))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var value map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&value); err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, value
	}
	status, _ := postJSON(actorB, "/api/v1/invites/redeem", "redeem-key-0001", map[string]string{"token": invite["token"].(string)})
	if status != 200 {
		t.Fatalf("redemption status %d", status)
	}
	status, _ = postJSON(actorB, "/api/v1/invites/redeem", "redeem-key-0001", map[string]string{"token": invite["token"].(string)})
	if status != 200 {
		t.Fatalf("redemption replay status %d", status)
	}
	status, _ = postJSON(actorB, "/api/v1/invites/redeem", "redeem-key-0002", map[string]string{"token": invite["token"].(string)})
	if status != 409 {
		t.Fatalf("duplicate redemption status %d", status)
	}
	var versionID string
	var revision int64
	if err := pool.QueryRow(ctx, `SELECT v.id::text,a.revision FROM public.versions v JOIN public.agreements a ON a.id=v.agreement_id WHERE a.id=$1 AND v.version_no=1`, id).Scan(&versionID, &revision); err != nil {
		t.Fatal(err)
	}
	term := map[string]any{"stable_term_key": "delivery", "description": "Synthetic delivery", "acceptance_criteria": []string{"Works"}, "review_days": 2, "payment_due_days": 3, "amount_minor": 50000}
	putBody, _ := json.Marshal(map[string]any{"expected_revision": revision, "terms": []any{term}})
	putReq, err := http.NewRequest(http.MethodPut, server.URL+"/api/v1/agreements/"+id+"/versions/"+versionID, bytes.NewReader(putBody))
	if err != nil {
		t.Fatal(err)
	}
	putReq.Header.Set("Authorization", "Bearer "+sign(actorA))
	putReq.Header.Set("Content-Type", "application/json")
	putReq.Header.Set("Idempotency-Key", "edit-key-0001")
	putResp, err := server.Client().Do(putReq)
	if err != nil {
		t.Fatal(err)
	}
	if putResp.StatusCode != 200 {
		t.Fatalf("draft edit status %d", putResp.StatusCode)
	}
	putResp.Body.Close()
	revision++
	versionPath := "/api/v1/agreements/" + id + "/versions/" + versionID
	status, proposed := postJSON(actorA, versionPath+"/propose", "propose-key-0001", map[string]any{"expected_revision": revision})
	if status != 200 {
		t.Fatalf("proposal status %d: %v", status, proposed)
	}
	revision++
	approval := map[string]any{"agreement_id": id, "version_id": versionID, "canonical_schema_version": 1, "content_hash": proposed["content_hash"], "expected_revision": revision}
	status, _ = postJSON(actorA, versionPath+"/approve", "impersonate-key-0001", map[string]any{"agreement_id": id, "version_id": versionID, "canonical_schema_version": 1, "content_hash": proposed["content_hash"], "expected_revision": revision, "user_id": actorB})
	if status != 422 {
		t.Fatalf("client supplied actor status %d", status)
	}
	status, _ = postJSON("f9c5cb9d-54f4-4c63-8a43-d8f9e7cc5d53", versionPath+"/approve", "unrelated-key-0001", approval)
	if status != 404 {
		t.Fatalf("unrelated approval status %d", status)
	}
	status, firstApproval := postJSON(actorB, versionPath+"/approve", "approve-key-0001", approval)
	if status != 200 || firstApproval["active"] != false {
		t.Fatalf("first approval status %d: %v", status, firstApproval)
	}
	revision++
	approval["expected_revision"] = revision
	status, secondApproval := postJSON(actorA, versionPath+"/approve", "approve-key-0001", approval)
	if status != 200 || secondApproval["active"] != true {
		t.Fatalf("second approval status %d: %v", status, secondApproval)
	}
	status, replayApproval := postJSON(actorB, versionPath+"/approve", "approve-key-0001", map[string]any{"agreement_id": id, "version_id": versionID, "canonical_schema_version": 1, "content_hash": proposed["content_hash"], "expected_revision": revision - 1})
	if status != 200 || !reflect.DeepEqual(firstApproval, replayApproval) {
		t.Fatalf("approval replay status %d: %v", status, replayApproval)
	}
	var activeState string
	var obligationCount int
	if err := pool.QueryRow(ctx, `SELECT a.state,(SELECT count(*) FROM public.obligations WHERE agreement_id=a.id) FROM public.agreements a WHERE a.id=$1`, id).Scan(&activeState, &obligationCount); err != nil {
		t.Fatal(err)
	}
	if activeState != "ACTIVE" || obligationCount != 1 {
		t.Fatalf("activation state=%s obligations=%d", activeState, obligationCount)
	}
	putReq, err = http.NewRequest(http.MethodPut, server.URL+versionPath, bytes.NewReader(putBody))
	if err != nil {
		t.Fatal(err)
	}
	putReq.Header.Set("Authorization", "Bearer "+sign(actorA))
	putReq.Header.Set("Content-Type", "application/json")
	putReq.Header.Set("Idempotency-Key", "post-approval-edit-key-0001")
	putResp, err = server.Client().Do(putReq)
	if err != nil {
		t.Fatal(err)
	}
	if putResp.StatusCode != 409 {
		t.Fatalf("approved term edit status %d", putResp.StatusCode)
	}
	putResp.Body.Close()
	t.Log("HTTP agreement initial=201 replay=201 conflict=409 restart=201 actor_scope=201 concurrent=201/201; invite replay=201 conflict=409 unrelated=404; redemption=200 replay=200 duplicate=409; actor spoof=422 unrelated approval=404 first approval=200 active=false second=200 active=true approval replay=200 approved edit=409")
}
