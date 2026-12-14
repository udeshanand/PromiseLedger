package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/promiseledger/promiseledger/backend/internal/ai"
	"github.com/promiseledger/promiseledger/backend/internal/config"
	"github.com/promiseledger/promiseledger/backend/internal/database"
)

func TestPhase4APostgresExtractionAuthorizationAndDomainInvariants(t *testing.T) {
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
	var version string
	if err := pool.QueryRow(ctx, "SHOW server_version").Scan(&version); err != nil {
		t.Fatal(err)
	}
	t.Logf("PostgreSQL %s", version)
	client, provider, outsider := phase3PostgresUsers(t, ctx, pool)
	var calls atomic.Int32
	started, release := make(chan struct{}, 1), make(chan struct{})
	const excerpt = "Deliverable: Publish synthetic handbook"
	const providerSentinel = "fixture upstream private response"
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/api/status" {
			fmt.Fprint(w, `{"cloud":{"disabled":true,"source":"env"}}`)
			return
		}
		calls.Add(1)
		var request struct {
			Model    string
			Messages []struct{ Content string }
		}
		if r.URL.Path != "/api/chat" || json.NewDecoder(r.Body).Decode(&request) != nil || len(request.Messages) != 2 {
			http.Error(w, "wrong fixture request", 400)
			return
		}
		var source ai.Source
		if json.Unmarshal([]byte(request.Messages[1].Content), &source) != nil || !strings.HasPrefix(source.Text, excerpt) {
			http.Error(w, "wrong source", 400)
			return
		}
		if strings.Contains(source.Text, "fixture failure") {
			http.Error(w, providerSentinel, 503)
			return
		}
		if strings.Contains(source.Text, "membership check") {
			started <- struct{}{}
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
		}
		content := fmt.Sprintf(`{"source_id":%q,"source_sha256":%q,"terms":[1]}`, source.ID, source.SHA256)
		_ = json.NewEncoder(w).Encode(map[string]any{"model": request.Model, "done": true, "done_reason": "stop", "message": map[string]string{"role": "assistant", "content": content}})
	}))
	defer fixture.Close()
	cfg := config.Config{Environment: "development", Mode: "local", OllamaEnabled: true, OllamaBaseURL: fixture.URL, OllamaModel: "qwen2.5:3b", RequestTimeoutSec: 15, BodyLimitBytes: 1 << 20,
		JWTIssuer: "https://fixture.invalid/auth/v1", JWKSURL: "https://fixture.invalid/jwks", JWTAudience: "authenticated", JWTAlgorithms: []string{"HS256"}, JWTHS256Secret: strings.Repeat("synthetic-", 4)}
	var logs bytes.Buffer
	server := NewServer(cfg, pool, slog.New(slog.NewTextHandler(&logs, nil)))
	request := func(handler http.Handler, actor, method, path, key string, value any) *httptest.ResponseRecorder {
		var body []byte
		if value != nil {
			body, _ = json.Marshal(value)
		}
		r := httptest.NewRequest(method, "/api/v1"+path, bytes.NewReader(body))
		if actor != "" {
			claims := jwt.MapClaims{"sub": actor, "aud": cfg.JWTAudience, "iss": cfg.JWTIssuer, "exp": time.Now().Add(time.Minute).Unix()}
			token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(cfg.JWTHS256Secret))
			r.Header.Set("Authorization", "Bearer "+token)
		}
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", key)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	assert := func(w *httptest.ResponseRecorder, want int, out any) {
		t.Helper()
		if w.Code != want {
			t.Fatalf("HTTP %d, want %d: %s", w.Code, want, w.Body.String())
		}
		if out != nil && json.Unmarshal(w.Body.Bytes(), out) != nil {
			t.Fatal("expected JSON response")
		}
	}
	base := func(a agreementView) string { return "/agreements/" + a.ID }
	create := func(key string) agreementView {
		var agreement agreementView
		assert(request(server.Handler(), client, "POST", "/agreements", key, map[string]string{"title": "Synthetic Phase 4A", "party": "CLIENT"}), 201, &agreement)
		if _, err := pool.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'PROVIDER')`, agreement.ID, provider); err != nil {
			t.Fatal(err)
		}
		return agreement
	}
	agreement, revoked := create("synthetic-ai-create-1"), create("synthetic-ai-create-2")
	snapshot := func() map[string]string {
		state := make(map[string]string)
		for _, table := range []string{"agreements", "versions", "terms", "approvals", "obligations", "submissions", "payments", "documents", "evidence", "disputes", "correction_approvals", "closure_votes", "audit_events", "idempotency_keys"} {
			var digest string
			ident := pgx.Identifier{"public", table}.Sanitize()
			// Other Go packages run their own database fixtures concurrently.
			scope := "agreement_id IN ($1,$2)"
			args := []any{agreement.ID, revoked.ID}
			switch table {
			case "agreements":
				scope = "id IN ($1,$2)"
			case "idempotency_keys":
				scope = "actor_id IN ($1,$2,$3)"
				args = []any{client, provider, outsider}
			}
			if err := pool.QueryRow(ctx, `SELECT md5(COALESCE(string_agg(j,E'\n' ORDER BY j),'')) FROM (SELECT to_jsonb(t)::text AS j FROM `+ident+` t WHERE `+scope+`) snapshot`, args...).Scan(&digest); err != nil {
				t.Fatal(err)
			}
			state[table] = digest
		}
		return state
	}
	before := snapshot()
	aiBase := base(agreement) + "/ai"
	preview := func(actor, path, text string) ai.Preview {
		var p ai.Preview
		w := request(server.Handler(), actor, "POST", path+"/preview", "", map[string]string{"text": text})
		assert(w, 200, &p)
		if w.Header().Get("Cache-Control") != "no-store" || p.Source.Text != text {
			t.Fatal("preview text/cache contract")
		}
		return p
	}
	run := func(actor, path, id, text string, confirm bool) *httptest.ResponseRecorder {
		return request(server.Handler(), actor, "POST", path+"/runs", "", aiRequest{Text: text, PreviewID: id, Confirm: confirm})
	}
	p := preview(client, aiBase, excerpt)
	assert(run("", aiBase, p.ID, excerpt, true), 401, nil)
	assert(request(server.Handler(), outsider, "POST", aiBase+"/preview", "", map[string]string{"text": excerpt}), 404, nil)
	assert(run(outsider, aiBase, p.ID, excerpt, true), 404, nil)
	assert(run(provider, aiBase, p.ID, excerpt, true), 409, nil)
	assert(run(client, base(revoked)+"/ai", p.ID, excerpt, true), 409, nil)
	assert(run(client, aiBase, p.ID, excerpt+" changed", true), 409, nil)
	assert(run(client, aiBase, p.ID, excerpt, false), 422, nil)
	assert(request(server.Handler(), client, "POST", aiBase+"/preview", "", map[string]string{"text": excerpt, "actor_id": outsider, "provider_url": "https://fixture.invalid"}), 422, nil)
	for _, env := range []string{"production", "test", "development"} {
		other := cfg
		other.Environment = env
		if env == "development" {
			other.Mode = "cloud"
		}
		assert(request(NewServer(other, pool, nil).Handler(), client, "POST", aiBase+"/preview", "", map[string]string{"text": excerpt}), 404, nil)
	}
	disabled := cfg
	disabled.OllamaEnabled = false
	manual := NewServer(disabled, pool, nil).Handler()
	var state map[string]bool
	assert(request(manual, client, "GET", aiBase, "", nil), 200, &state)
	if state["enabled"] {
		t.Fatal("AI on with flag disabled")
	}
	assert(request(manual, client, "POST", aiBase+"/preview", "", map[string]string{"text": excerpt}), 503, nil)
	assert(request(manual, client, "GET", base(agreement)+"/versions", "", nil), 200, nil)
	if calls.Load() != 0 {
		t.Fatalf("denied requests dispatched %d times", calls.Load())
	}
	t.Log("Denied/invalid/disabled requests and previews: 0 inference dispatches")

	var suggestion ai.Result
	assert(run(client, aiBase, p.ID, excerpt, true), 200, &suggestion)
	if len(suggestion.Terms) != 1 || suggestion.Terms[0].AmountMinor != nil || suggestion.Terms[0].DueAt != nil {
		t.Fatal("unexpected grounded result")
	}
	assert(run(client, aiBase, p.ID, excerpt, true), 409, nil)
	p = preview(provider, aiBase, excerpt)
	assert(run(provider, aiBase, p.ID, excerpt, true), 200, nil)
	if calls.Load() != 2 {
		t.Fatal("expected one dispatch per member")
	}

	failedText := excerpt + "\n\nfixture failure"
	p = preview(client, aiBase, failedText)
	w := run(client, aiBase, p.ID, failedText, true)
	assert(w, 503, nil)
	if strings.Contains(w.Body.String(), providerSentinel) || strings.Contains(w.Body.String(), excerpt) {
		t.Fatal("sensitive upstream content in error")
	}

	revokedBase := base(revoked) + "/ai"
	revocationText := excerpt + "\n\nmembership check"
	p = preview(provider, revokedBase, revocationText)
	answered := make(chan *httptest.ResponseRecorder, 1)
	go func() { answered <- run(provider, revokedBase, p.ID, revocationText, true) }()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("fixture was not dispatched")
	}
	assert(run(provider, revokedBase, p.ID, revocationText, true), 409, nil)
	_, err = pool.Exec(ctx, `DELETE FROM public.memberships WHERE agreement_id=$1 AND user_id=$2`, revoked.ID, provider)
	close(release)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case answer := <-answered:
		assert(answer, 404, nil)
	case <-time.After(5 * time.Second):
		t.Fatal("pending response did not finish")
	}
	assert(run(provider, revokedBase, p.ID, revocationText, true), 404, nil)
	if calls.Load() != 4 || strings.Contains(logs.String(), excerpt) || strings.Contains(logs.String(), providerSentinel) {
		t.Fatal("dispatch count or log redaction failed")
	}
	if after := snapshot(); !reflect.DeepEqual(before, after) {
		t.Fatalf("AI changed core database state: before=%v after=%v", before, after)
	}
	t.Log("4 fixture dispatches: 2 delivered member results, 1 sanitized upstream failure, 1 result withheld after membership removal. Core and audit/idempotency snapshots unchanged across 14 tables.")

	// The user explicitly edits and saves reviewed values through the existing ordinary draft API.
	var versions []versionView
	assert(request(manual, client, "GET", base(agreement)+"/versions", "", nil), 200, &versions)
	path := base(agreement) + "/versions/" + versions[0].ID
	edit := map[string]any{"expected_revision": agreement.Revision, "terms": []termInput{{StableTermKey: "handbook", Description: suggestion.Terms[0].Description, AcceptanceCriteria: []string{}, AmountMinor: 1250}}}
	var saved struct{ Revision int64 }
	assert(request(manual, client, "PUT", path, "synthetic-ai-manual-save", edit), 200, &saved)
	var proposal struct {
		Revision    int64
		ContentHash string `json:"content_hash"`
	}
	assert(request(manual, client, "POST", path+"/propose", "synthetic-ai-manual-propose", map[string]int64{"expected_revision": saved.Revision}), 200, &proposal)
	edit["expected_revision"] = proposal.Revision
	assert(request(manual, client, "PUT", path, "synthetic-ai-immutable-edit", edit), 409, nil)
	approval := map[string]any{"agreement_id": agreement.ID, "version_id": versions[0].ID, "canonical_schema_version": 1, "content_hash": strings.Repeat("0", 64), "expected_revision": proposal.Revision}
	assert(request(manual, client, "POST", path+"/approve", "synthetic-ai-bad-hash", approval), 409, nil)
	approval["content_hash"] = proposal.ContentHash
	for i, actor := range []string{client, provider} {
		var approved struct {
			Active   bool
			Revision int64
		}
		assert(request(manual, actor, "POST", path+"/approve", fmt.Sprintf("synthetic-ai-approval-%d", i), approval), 200, &approved)
		if approved.Active != (i == 1) {
			t.Fatal("activation did not require two exact approvals")
		}
		approval["expected_revision"] = approved.Revision
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.obligations WHERE agreement_id=$1`, agreement.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("manual activation count=%d err=%v", count, err)
	}
	t.Log("Manual editing, proposal, immutable terms and exact bilateral activation passed with AI disabled.")
}
