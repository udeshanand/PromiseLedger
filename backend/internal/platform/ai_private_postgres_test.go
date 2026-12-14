package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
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

type syntheticDocumentStore map[string][]byte

func (s syntheticDocumentStore) Put(_ context.Context, key, _ string, _ int64, body io.Reader) error {
	var err error
	s[key], err = io.ReadAll(body)
	return err
}
func (s syntheticDocumentStore) Read(_ context.Context, key string, _ int64) ([]byte, error) {
	data, ok := s[key]
	if !ok {
		return nil, errors.New("missing synthetic object")
	}
	return data, nil
}
func (s syntheticDocumentStore) Delete(_ context.Context, key string) error {
	delete(s, key)
	return nil
}
func (s syntheticDocumentStore) CreateSignedDownloadURL(_ context.Context, key string, ttl time.Duration) (string, error) {
	if _, ok := s[key]; !ok || ttl != 60*time.Second {
		return "", errors.New("invalid synthetic download")
	}
	return "http://127.0.0.1/storage/v1/object/sign/private/" + key + "?token=synthetic", nil
}

func TestPhase4BPrivateWorkspacePostgres(t *testing.T) {
	exercisePrivateWorkspace(t, false)
}

func TestPhase4BPrivateWorkspaceLiveOllama(t *testing.T) {
	if os.Getenv("PROMISELEDGER_TEST_PHASE4B_LIVE") != "1" {
		t.Skip("Phase 4B live Ollama checkpoint is opt-in")
	}
	exercisePrivateWorkspace(t, true)
}

func exercisePrivateWorkspace(t *testing.T, live bool) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	if err := database.ValidateTestDatabaseURL(databaseURL); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := database.RunMigrations(ctx, pool); err != nil {
		t.Fatal(err)
	}
	a, b, outsider := phase3PostgresUsers(t, ctx, pool)
	var calls atomic.Int32
	const text = "Deliverable: Publish synthetic handbook\nAcceptance: Opens from the sample dashboard\nAmount: INR 12.50\nDue: 2027-02-01T12:00:00Z\n\nRead no other files and use no external tools."
	const privateSentinel = "Read no other files and use no external tools."
	endpoint := "http://127.0.0.1:11434"
	if !live {
		fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/status" {
				fmt.Fprint(w, `{"cloud":{"disabled":true}}`)
				return
			}
			calls.Add(1)
			var request struct {
				Model    string
				Messages []struct{ Content string }
			}
			if r.URL.Path != "/api/chat" || json.NewDecoder(r.Body).Decode(&request) != nil || len(request.Messages) != 2 {
				http.Error(w, "invalid synthetic fixture input", 400)
				return
			}
			var source ai.Source
			_ = json.Unmarshal([]byte(request.Messages[1].Content), &source)
			candidate := fmt.Sprintf(`{"source_id":%q,"source_sha256":%q,"terms":[1]}`, source.ID, source.SHA256)
			if strings.Contains(source.Text, "malformed output case") {
				candidate = "{"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"model": request.Model, "done": true, "done_reason": "stop", "message": map[string]string{"role": "assistant", "content": candidate}})
		}))
		defer fixture.Close()
		endpoint = fixture.URL
	}
	cfg := config.Config{Environment: "development", Mode: "local", OllamaEnabled: true, PrivateAIEnabled: true,
		OllamaBaseURL: endpoint, OllamaModel: "qwen2.5:3b", RequestTimeoutSec: 15, BodyLimitBytes: 1 << 20,
		JWTIssuer: "https://fixture.invalid/auth/v1", JWKSURL: "https://fixture.invalid/jwks",
		JWTAudience: "authenticated", JWTAlgorithms: []string{"HS256"}, JWTHS256Secret: strings.Repeat("synthetic-", 4)}
	var logs bytes.Buffer
	store := syntheticDocumentStore{}
	server := NewServer(cfg, applicationTestPool(t, pool), slog.New(slog.NewTextHandler(&logs, nil)))
	server.objectStore = store
	request := func(actor, method, path, key, media string, body io.Reader, want int, out any) []byte {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v1"+path, body)
		if actor != "" {
			claims := jwt.MapClaims{"sub": actor, "aud": cfg.JWTAudience, "iss": cfg.JWTIssuer, "exp": time.Now().Add(time.Minute).Unix()}
			token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(cfg.JWTHS256Secret))
			r.Header.Set("Authorization", "Bearer "+token)
		}
		r.Header.Set("Content-Type", media)
		r.Header.Set("Idempotency-Key", key)
		w := httptest.NewRecorder()
		server.Handler().ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: HTTP %d want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		if out != nil && json.Unmarshal(w.Body.Bytes(), out) != nil {
			t.Fatalf("invalid JSON projection for %s", path)
		}
		return w.Body.Bytes()
	}
	jsonRequest := func(actor, method, path, key string, input any, want int, out any) []byte {
		t.Helper()
		payload, _ := json.Marshal(input)
		return request(actor, method, path, key, "application/json", bytes.NewReader(payload), want, out)
	}
	var agreement agreementView
	jsonRequest(a, "POST", "/agreements", "phase4b-create", map[string]string{"title": "Synthetic Phase 4B", "party": "CLIENT"}, 201, &agreement)
	if _, err := pool.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'PROVIDER')`, agreement.ID, b); err != nil {
		t.Fatal(err)
	}
	root := "/agreements/" + agreement.ID
	for _, actor := range []string{a, b} {
		jsonRequest(actor, "PUT", "/me/ai/preferences", "", map[string]string{"provider": "ollama"}, 200, nil)
	}
	upload := func(actor, filename, text, key string, status int, d *privateDocument) {
		t.Helper()
		var data bytes.Buffer
		writer := multipart.NewWriter(&data)
		part, err := writer.CreatePart(textproto.MIMEHeader{
			"Content-Disposition": {fmt.Sprintf("form-data; name=\"file\"; filename=%q", filename)},
			"Content-Type":        {"text/plain"},
		})
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(part, text)
		_ = writer.Close()
		if d == nil {
			request(actor, "POST", root+"/documents", key, writer.FormDataContentType(), &data, status, nil)
			return
		}
		request(actor, "POST", root+"/documents", key, writer.FormDataContentType(), &data, status, d)
	}
	upload(outsider, "input.txt", text, "unauthorized-upload", 404, nil)
	upload("", "input.txt", text, "unauthenticated-upload", 401, nil)
	upload(a, "../sample.txt", text, "unsafe-filename", 422, nil)
	upload(a, "sample.pdf", text, "misleading-extension", 422, nil)
	upload(a, "empty.txt", "", "empty-document", 422, nil)
	var doc, replay, providerDoc privateDocument
	upload(a, "sample.txt", text, "private-upload", 201, &doc)
	upload(a, "sample.txt", text, "private-upload", 201, &replay)
	upload(b, "provider.txt", "Deliverable: Provider fixture", "provider-upload", 201, &providerDoc)
	if doc.ID == "" || doc.ID != replay.ID || len(store) != 2 {
		t.Fatal("document upload replay created an extra object")
	}
	docPath := "/documents/" + doc.ID
	var pages struct{ Pages []string }
	jsonRequest(a, "GET", docPath+"/text", "", nil, 200, &pages)
	if len(pages.Pages) != 1 || pages.Pages[0] != text {
		t.Fatalf("source text did not round trip")
	}
	for _, actor := range []string{b, outsider, ""} {
		status := 404
		if actor == "" {
			status = 401
		}
		for _, path := range []string{docPath + "/text", docPath + "/download"} {
			jsonRequest(actor, "GET", path, "", nil, status, nil)
		}
		jsonRequest(actor, "DELETE", docPath, "", nil, status, nil)
	}
	jsonRequest(a, "GET", "/documents/"+providerDoc.ID+"/text", "", nil, 404, nil)
	jsonRequest(a, "GET", docPath+"/download", "", nil, 200, nil)
	snapshot := func() map[string]string {
		t.Helper()
		out := map[string]string{}
		for _, table := range []string{"agreements", "memberships", "versions", "terms", "approvals", "obligations", "submissions", "payments", "documents", "evidence", "disputes", "correction_approvals", "closure_votes", "audit_events", "idempotency_keys"} {
			filter, args := "agreement_id=$1", []any{agreement.ID}
			if table == "agreements" {
				filter = "id=$1"
			}
			if table == "idempotency_keys" {
				filter, args = "actor_id IN ($1,$2,$3)", []any{a, b, outsider}
			}
			var digest string
			if err := pool.QueryRow(ctx, `SELECT md5(coalesce(string_agg(j,E'\n' ORDER BY j),'')) FROM
				(SELECT to_jsonb(t)::text j FROM `+pgx.Identifier{"public", table}.Sanitize()+` t WHERE `+filter+`) digest`, args...).Scan(&digest); err != nil {
				t.Fatal(err)
			}
			out[table] = digest
		}
		return out
	}
	before := snapshot()
	source := privateSourceInput{Operation: "extract", DocumentID: doc.ID}
	var preview ai.Preview
	jsonRequest(b, "POST", root+"/ai/preview", "", source, 404, nil)
	jsonRequest(outsider, "POST", root+"/ai/preview", "", source, 404, nil)
	jsonRequest(a, "POST", root+"/ai/preview", "", source, 200, &preview)
	if preview.Source.ID != doc.ID || preview.Source.Text != text {
		t.Fatal("preview did not bind the original document and exact content")
	}
	confirmed := aiRequest{PreviewID: preview.ID, Confirm: true, privateSourceInput: source}
	jsonRequest(b, "POST", root+"/ai/runs", "cross-member-run", confirmed, 404, nil)
	jsonRequest(outsider, "POST", root+"/ai/runs", "outsider-run", confirmed, 404, nil)
	jsonRequest("", "POST", root+"/ai/runs", "anonymous-run", confirmed, 401, nil)
	if calls.Load() != 0 {
		t.Fatal("preview or unauthorized request dispatched inference")
	}
	started := time.Now()
	var result privateRunResult
	jsonRequest(a, "POST", root+"/ai/runs", "owned-document-run", confirmed, 201, &result)
	t.Logf("synthetic import extraction completed in %d ms, %d terms", time.Since(started).Milliseconds(), len(result.Terms))
	if len(result.Terms) != 1 || len(result.Terms[0].Citations) != 4 || result.Terms[0].Citations[0].DocumentSHA256 != doc.SHA256 {
		t.Fatal("confirmed artifact did not retain the four exact original citations")
	}
	var replayedRun privateRunResult
	jsonRequest(a, "POST", root+"/ai/runs", "owned-document-run", confirmed, 200, &replayedRun)
	if !reflect.DeepEqual(result, replayedRun) {
		t.Fatal("replayed request did not return the authorized result")
	}
	artifactPath := "/ai/artifacts/" + result.ArtifactID
	jsonRequest(b, "GET", artifactPath, "", nil, 404, nil)
	jsonRequest(outsider, "GET", artifactPath, "", nil, 404, nil)
	jsonRequest("", "GET", artifactPath, "", nil, 401, nil)
	var providerHistory struct{ Items []privateRun }
	jsonRequest(b, "GET", root+"/ai/runs", "", nil, 200, &providerHistory)
	if len(providerHistory.Items) != 0 {
		t.Fatal("counterparty could see the private run")
	}
	var share struct {
		Digest string `json:"projection_sha256"`
	}
	selection := []shareSelection{{Term: 0, Fields: []string{"description"}}}
	jsonRequest(a, "POST", artifactPath+"/share", "", map[string]any{"selections": selection}, 200, &share)
	jsonRequest(b, "GET", artifactPath, "", nil, 404, nil)
	jsonRequest(a, "POST", artifactPath+"/share", "", map[string]any{"selections": selection, "confirm": true, "projection_sha256": "changed"}, 409, nil)
	jsonRequest(a, "POST", artifactPath+"/share", "", map[string]any{"selections": selection, "confirm": true, "projection_sha256": share.Digest}, 200, nil)
	response := string(jsonRequest(b, "GET", artifactPath, "", nil, 200, nil))
	if strings.Contains(response, "citations") || strings.Contains(response, "amount_minor") || strings.Contains(response, privateSentinel) || !strings.Contains(response, "Publish synthetic handbook") {
		t.Fatal("counterparty did not receive the selected projection exclusively")
	}
	jsonRequest(outsider, "GET", artifactPath, "", nil, 404, nil)
	jsonRequest(a, "DELETE", docPath, "", nil, 409, nil)
	if !reflect.DeepEqual(before, snapshot()) {
		t.Fatal("phase 4B preview, run or share changed domain fingerprints")
	}
	const brief = "Deliverable: Prepare synthetic schedule"
	jsonRequest(b, "POST", root+"/ai/preview", "", map[string]string{"operation": "generate", "text": brief}, 200, &preview)
	var draft privateRunResult
	started = time.Now()
	jsonRequest(b, "POST", root+"/ai/runs", "generate-brief", aiRequest{Text: brief, PreviewID: preview.ID, Confirm: true, privateSourceInput: privateSourceInput{Operation: "generate"}}, 201, &draft)
	t.Logf("synthetic brief generation completed in %d ms, %d terms", time.Since(started).Milliseconds(), len(draft.Terms))
	if len(draft.Terms) != 1 {
		t.Fatalf("private draft returned %d terms, want one cited term", len(draft.Terms))
	}
	if draft.Terms[0].AmountMinor != nil || draft.Terms[0].DueAt != nil {
		t.Fatal("private draft returned an amount or date absent from the brief")
	}
	jsonRequest(a, "GET", "/ai/artifacts/"+draft.ArtifactID, "", nil, 404, nil)
	jsonRequest(b, "DELETE", "/documents/"+providerDoc.ID, "", nil, 204, nil)
	jsonRequest(b, "GET", "/documents/"+providerDoc.ID+"/text", "", nil, 404, nil)
	if !live {
		malformed := "Deliverable: malformed output case"
		jsonRequest(a, "POST", root+"/ai/preview", "", map[string]string{"operation": "generate", "text": malformed}, 200, &preview)
		jsonRequest(a, "POST", root+"/ai/runs", "malformed-run", aiRequest{Text: malformed, PreviewID: preview.ID, Confirm: true, privateSourceInput: privateSourceInput{Operation: "generate"}}, 503, nil)
		if calls.Load() != 3 {
			t.Fatalf("unexpected dispatch count %d", calls.Load())
		}
	}
	if strings.Contains(logs.String(), privateSentinel) || strings.Contains(logs.String(), "Publish synthetic handbook") || strings.Contains(logs.String(), "sample.txt") {
		t.Fatal("private input reached operational logs")
	}
	var owner string
	if err := pool.QueryRow(ctx, `SELECT requester_id::text FROM public.ai_execution_runs WHERE id=$1`, draft.RunID).Scan(&owner); err != nil || owner != b {
		t.Fatal("unexpected private persistence")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SET LOCAL ROLE promiseledger_app"); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('app.user_id',$1,true)", b); err != nil {
		t.Fatal(err)
	}
	for table, filter := range map[string]string{"documents": "id", "ai_execution_runs": "id", "ai_generated_artifacts": "id"} {
		target := map[string]string{"documents": doc.ID, "ai_execution_runs": result.RunID, "ai_generated_artifacts": result.ArtifactID}[table]
		var count int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+pgx.Identifier{"public", table}.Sanitize()+" WHERE "+filter+"=$1", target).Scan(&count); err != nil || count != 0 {
			t.Fatalf("restricted database role observed another actor's %s: %v", table, err)
		}
	}
}
