package platform

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/promiseledger/promiseledger/backend/internal/ai"
	"github.com/promiseledger/promiseledger/backend/internal/config"
	"github.com/promiseledger/promiseledger/backend/internal/database"
)

// Explicitly opt in only on the isolated database and with the authorized model.
func TestPhase4ALiveOllamaCheckpoint(t *testing.T) {
	if os.Getenv("PROMISELEDGER_TEST_LIVE_OLLAMA") != "1" {
		t.Skip("live Ollama checkpoint is opt-in")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	url := os.Getenv("TEST_DATABASE_URL")
	if err := database.ValidateTestDatabaseURL(url); err != nil {
		t.Fatal("isolated TEST_DATABASE_URL required")
	}
	cfg, err := config.LoadFrom(func(key string) (string, bool) {
		settings := map[string]string{
			"APP_ENV": "development", "APP_MODE": "local", "AI_OLLAMA_ENABLED": "true",
			"OLLAMA_BASE_URL": "http://127.0.0.1:11434", "OLLAMA_MODEL": "qwen2.5:3b",
			"SUPABASE_URL": "http://127.0.0.1:54321", "SUPABASE_JWT_ALLOWED_ALGORITHMS": "HS256",
		}
		if key == "SUPABASE_JWT_HS256_SECRET" {
			return hex.EncodeToString(randBytes(t)), true
		}
		value, ok := settings[key]
		return value, ok
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../../evidence/phase-4/phase-4a1-benchmark.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		ID, Format, Text string
	}
	if err := json.Unmarshal(data, &cases); err != nil || len(cases) < 10 {
		t.Fatalf("invalid benchmark corpus: %v", err)
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal("could not initialize isolated test pool")
	}
	defer pool.Close()
	if err := database.RunMigrations(ctx, pool); err != nil {
		t.Fatal(err)
	}
	memberA, memberB, outsider := phase3PostgresUsers(t, ctx, pool)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	start := func(cfg config.Config) *httptest.Server {
		s := httptest.NewUnstartedServer(NewServer(cfg, pool, logger).Handler())
		s.Config.ReadHeaderTimeout = 5 * time.Second
		s.Config.ReadTimeout = 30 * time.Second
		s.Config.WriteTimeout = 60 * time.Second
		s.Start()
		t.Cleanup(s.Close)
		return s
	}
	live := start(cfg)
	tokens := make(map[string]string)
	for _, id := range []string{memberA, memberB, outsider} {
		claims := jwt.MapClaims{"sub": id, "aud": cfg.JWTAudience, "iss": cfg.JWTIssuer, "exp": time.Now().Add(10 * time.Minute).Unix()}
		tokens[id], err = jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(cfg.JWTHS256Secret))
		if err != nil {
			t.Fatal(err)
		}
	}
	request := func(server *httptest.Server, actor, method, path string, body any) (int, []byte, int64) {
		t.Helper()
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequestWithContext(ctx, method, server.URL+"/api/v1"+path, bytes.NewReader(payload))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+tokens[actor])
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", hex.EncodeToString(randBytes(t)))
		sent := time.Now()
		res, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		raw, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, raw, time.Since(sent).Milliseconds()
	}
	assert := func(status, want int, raw []byte, target any) {
		t.Helper()
		if status != want {
			t.Fatalf("HTTP %d, want %d: %s", status, want, raw)
		}
		if target != nil {
			if err := json.Unmarshal(raw, target); err != nil {
				t.Fatal(err)
			}
		}
	}
	snapshot := func() map[string]string {
		t.Helper()
		state := map[string]string{}
		for _, table := range []string{"agreements", "memberships", "versions", "terms", "approvals", "obligations", "submissions", "payments", "documents", "evidence", "disputes", "correction_approvals", "closure_votes", "audit_events", "idempotency_keys"} {
			var digest string
			ident := pgx.Identifier{"public", table}.Sanitize()
			if err := pool.QueryRow(ctx, `SELECT md5(COALESCE(string_agg(j,E'\n' ORDER BY j),'')) FROM (SELECT to_jsonb(t)::text AS j FROM `+ident+` t) snapshot`).Scan(&digest); err != nil {
				t.Fatal(err)
			}
			state[table] = digest
		}
		return state
	}
	var agreement agreementView
	status, raw, _ := request(live, memberA, "POST", "/agreements", map[string]string{"title": "Phase 4A.1 synthetic benchmark", "party": "CLIENT"})
	assert(status, 201, raw, &agreement)
	if _, err := pool.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'PROVIDER')`, agreement.ID, memberB); err != nil {
		t.Fatal(err)
	}
	base := "/agreements/" + agreement.ID
	checkpoint := snapshot()
	for _, route := range []struct{ method, suffix string }{{"GET", ""}, {"POST", "/preview"}, {"POST", "/runs"}} {
		status, raw, _ := request(live, outsider, route.method, base+"/ai"+route.suffix, nil)
		assert(status, 404, raw, nil)
	}
	t.Log("outsider denied on all three AI routes")
	ollama := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{}}
	for i, fixture := range cases {
		actor := []string{memberA, memberB}[i%2]
		status, raw, previewMS := request(live, actor, "POST", base+"/ai/preview", map[string]string{"text": fixture.Text})
		var preview ai.Preview
		assert(status, 200, raw, &preview)
		wantText, err := ai.NormalizeSource(fixture.Text)
		if err != nil || preview.Source.Text != wantText || preview.Source.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(wantText))) {
			t.Fatal("canonical preview or SHA-256 mismatch")
		}
		if i == 0 {
			status, raw, _ := request(live, actor, "POST", base+"/ai/runs", aiRequest{Text: fixture.Text, PreviewID: preview.ID})
			assert(status, 422, raw, nil)
		}
		var resident struct {
			Models []struct {
				Name     string
				SizeVRAM int64 `json:"size_vram"`
			}
		}
		res, err := ollama.Get(cfg.OllamaBaseURL + "/api/ps")
		if err != nil {
			t.Fatal(err)
		}
		if err := json.NewDecoder(res.Body).Decode(&resident); err != nil {
			res.Body.Close()
			t.Fatal(err)
		}
		res.Body.Close()
		var vram int64
		warm := false
		for _, model := range resident.Models {
			if model.Name == cfg.OllamaModel {
				warm, vram = true, model.SizeVRAM
			}
		}
		status, raw, runMS := request(live, actor, "POST", base+"/ai/runs", aiRequest{Text: fixture.Text, PreviewID: preview.ID, Confirm: true})
		if status == 200 {
			var result ai.Result
			assert(status, 200, raw, &result)
			if result.SourceID != preview.Source.ID || result.SourceSHA256 != preview.Source.SHA256 || result.Model != cfg.OllamaModel {
				t.Fatal("result did not bind to canonical preview and model")
			}
			runes := []rune(preview.Source.Text)
			for _, term := range result.Terms {
				if !term.NeedsReview {
					t.Fatal("unreviewed term")
				}
				for _, cite := range term.Citations {
					if cite.SourceID != result.SourceID || cite.SourceSHA256 != result.SourceSHA256 || cite.Page != nil || cite.Start == nil || cite.End == nil ||
						*cite.Start < 0 || *cite.Start >= *cite.End || *cite.End > len(runes) || string(runes[*cite.Start:*cite.End]) != cite.Quote {
						t.Fatal("invalid source citation")
					}
				}
			}
		}
		t.Logf("LIVE case=%s actor=%d warm=%t vram_bytes=%d preview_ms=%d run_ms=%d http=%d response=%s", fixture.ID, i%2+1, warm, vram, previewMS, runMS, status, raw)
	}
	if after := snapshot(); !reflect.DeepEqual(checkpoint, after) {
		t.Fatal("live AI changed database state")
	}
	t.Logf("all %d core and audit/idempotency table digests unchanged across live attempts", len(checkpoint))

	cfg.OllamaEnabled = false
	manual := start(cfg)
	status, raw, _ = request(manual, memberA, "POST", base+"/ai/preview", map[string]string{"text": cases[0].Text})
	assert(status, 503, raw, nil)
	var versions []versionView
	status, raw, _ = request(manual, memberA, "GET", base+"/versions", nil)
	assert(status, 200, raw, &versions)
	path := base + "/versions/" + versions[0].ID
	var saved struct{ Revision int64 }
	edit := map[string]any{"expected_revision": agreement.Revision, "terms": []termInput{{StableTermKey: "catalogue", Description: "Publish the synthetic catalogue", AcceptanceCriteria: []string{}, AmountMinor: 125000}}}
	status, raw, _ = request(manual, memberA, "PUT", path, edit)
	assert(status, 200, raw, &saved)
	var proposal struct {
		Revision    int64
		ContentHash string `json:"content_hash"`
	}
	status, raw, _ = request(manual, memberA, "POST", path+"/propose", map[string]int64{"expected_revision": saved.Revision})
	assert(status, 200, raw, &proposal)
	approval := map[string]any{"agreement_id": agreement.ID, "version_id": versions[0].ID, "canonical_schema_version": 1, "content_hash": proposal.ContentHash, "expected_revision": proposal.Revision}
	for i, actor := range []string{memberA, memberB} {
		var approved struct {
			Active   bool
			Revision int64
		}
		status, raw, _ = request(manual, actor, "POST", path+"/approve", approval)
		assert(status, 200, raw, &approved)
		if approved.Active != (i == 1) {
			t.Fatal("activation requires both approvals")
		}
		approval["expected_revision"] = approved.Revision
	}
	t.Log("manual save, proposal and two exact approvals passed with AI disabled")
}

func randBytes(t *testing.T) []byte {
	t.Helper()
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		t.Fatal(err)
	}
	return buf
}
