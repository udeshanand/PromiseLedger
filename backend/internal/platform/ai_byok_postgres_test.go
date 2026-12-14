package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/promiseledger/promiseledger/backend/internal/ai"
	"github.com/promiseledger/promiseledger/backend/internal/config"
	"github.com/promiseledger/promiseledger/backend/internal/database"
	"github.com/promiseledger/promiseledger/backend/internal/storage"
)

type syntheticCloud struct {
	calls  atomic.Int32
	before func(context.Context, string, string) error
}

func (f *syntheticCloud) Check(ctx context.Context, provider, model, key string) error {
	f.calls.Add(1)
	return f.before(ctx, provider, key)
}

func (f *syntheticCloud) Provider(provider, key string) ai.Provider {
	return syntheticCloudRequest{f, provider, key}
}

type syntheticCloudRequest struct {
	fixture       *syntheticCloud
	provider, key string
}

func (f syntheticCloudRequest) Infer(ctx context.Context, input ai.Input) (ai.Candidate, ai.Usage, error) {
	f.fixture.calls.Add(1)
	if err := f.fixture.before(ctx, f.provider, f.key); err != nil {
		return ai.Candidate{}, ai.Usage{}, err
	}
	start, end, review := 0, utf8.RuneCountInString(input.Source.Text), true
	return ai.Candidate{SchemaVersion: ai.SchemaVersion, SourceID: input.Source.ID, SourceSHA256: input.Source.SHA256,
		Terms: []ai.CandidateTerm{{
			Description: strings.TrimPrefix(input.Source.Text, "Deliverable: "), NeedsReview: &review,
			AcceptanceCriteria: []string{}, DueAt: json.RawMessage("null"), AmountMinor: json.RawMessage("null"),
			Citations: []ai.Citation{{Field: "description", Quote: input.Source.Text, Start: &start, End: &end}},
		}}, Warnings: []string{}}, ai.Usage{}, nil
}

func TestPhase4CCloudAuthorizationPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("isolated TEST_DATABASE_URL is required")
	}
	if err := database.ValidateTestDatabaseURL(dsn); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	pool, err := database.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := database.RunMigrations(ctx, pool); err != nil {
		t.Fatal(err)
	}
	a, b, outsider := phase3PostgresUsers(t, ctx, pool)
	cfg := config.Config{Environment: "development", Mode: "local", PrivateAIEnabled: true, ByokEnabled: true,
		RequestTimeoutSec: 15, BodyLimitBytes: 1 << 20,
		JWTIssuer: "https://fixture.invalid/auth/v1", JWKSURL: "https://fixture.invalid/jwks",
		JWTAudience: "authenticated", JWTAlgorithms: []string{"HS256"}, JWTHS256Secret: strings.Repeat("synthetic-", 4)}
	var logs bytes.Buffer
	appPool := applicationTestPool(t, pool)
	if appPool != pool {
		cfg.Environment, cfg.Mode = "production", "cloud"
	}
	server := NewServer(cfg, appPool, slog.New(slog.NewTextHandler(&logs, nil)))
	cfg.ByokEnabled = false
	disabled := NewServer(cfg, appPool, nil)
	store := syntheticDocumentStore{}
	server.objectStore = store
	const geminiKey = "first-party-fixture-key"
	const openAIKey = "second-party-fixture-key"
	cloud := &syntheticCloud{}
	cloud.before = func(_ context.Context, provider, key string) error {
		if (provider == "gemini" && key != geminiKey) || (provider == "openai" && key != openAIKey) {
			t.Error("adapter received a credential from the wrong requester or provider")
			return ai.InvalidKey
		}
		return nil
	}
	server.cloud = cloud
	request := func(app *Server, actor, method, path, key string, input any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(input)
		r := httptest.NewRequest(method, "/api/v1"+path, bytes.NewReader(raw))
		token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": actor, "aud": cfg.JWTAudience, "iss": cfg.JWTIssuer, "exp": time.Now().Add(time.Minute).Unix(),
		}).SignedString([]byte(cfg.JWTHS256Secret))
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", key)
		w := httptest.NewRecorder()
		app.Handler().ServeHTTP(w, r)
		return w
	}
	expect := func(actor, method, path, key string, input any, status int, result any) string {
		t.Helper()
		w := request(server, actor, method, path, key, input)
		body := w.Body.String()
		if strings.Contains(body, geminiKey) || strings.Contains(body, openAIKey) {
			t.Fatal("credential appeared in an API response")
		}
		if w.Code != status {
			t.Fatalf("%s %s: status %d want %d (%s)", method, path, w.Code, status, body)
		}
		if result != nil && json.Unmarshal(w.Body.Bytes(), result) != nil {
			t.Fatal("expected JSON")
		}
		return body
	}
	createAgreement := func() string {
		t.Helper()
		var agreement agreementView
		expect(a, "POST", "/agreements", "test-create-"+newRequestID(), map[string]string{"title": "Synthetic BYOK agreement", "party": "CLIENT"}, 201, &agreement)
		if _, err := pool.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'PROVIDER')`, agreement.ID, b); err != nil {
			t.Fatal(err)
		}
		return agreement.ID
	}
	id := createAgreement()
	root := "/agreements/" + id
	gemini := aiSelection{Provider: "gemini", Model: ai.GeminiModel}
	openai := aiSelection{Provider: "openai", Model: ai.OpenAIModel}
	preferences := "/me/ai/preferences"
	if !strings.Contains(expect(a, "GET", preferences, "", nil, 200, nil), "disabled") {
		t.Fatal("manual should be the default")
	}
	expect(a, "PUT", preferences, "", map[string]string{"provider": gemini.Provider}, 200, nil)
	expect(b, "PUT", preferences, "", map[string]string{"provider": openai.Provider}, 200, nil)
	if !strings.Contains(expect(a, "GET", preferences, "", nil, 200, nil), gemini.Provider) ||
		!strings.Contains(expect(b, "GET", preferences, "", nil, 200, nil), openai.Provider) {
		t.Fatal("preferences were not isolated")
	}
	grant := func(actor, root, provider string, allowed bool, status int) consentStatus {
		t.Helper()
		var result consentStatus
		expect(actor, "PUT", root+"/ai/consent?provider="+provider, "", map[string]any{
			"granted": allowed, "notice_version": cloudNoticeVersion,
		}, status, &result)
		return result
	}
	brief := "Deliverable: Prepare a synthetic checklist"
	source := map[string]any{"operation": "generate", "text": brief, "provider": gemini.Provider, "model": gemini.Model}
	expect(a, "POST", root+"/ai/preview", "", source, 403, nil)
	grant(a, root, gemini.Provider, true, 200)
	expect(a, "POST", root+"/ai/preview", "", source, 403, nil)
	grant(outsider, root, gemini.Provider, true, 404)
	if !grant(b, root, gemini.Provider, true, 200).Both {
		t.Fatal("bilateral grant was not recorded")
	}
	for _, actor := range []string{a, b} {
		grant(actor, root, openai.Provider, true, 200)
	}
	var preview ai.Preview
	expect(a, "POST", root+"/ai/preview", "", source, 200, &preview)
	input := aiRequest{Text: brief, PreviewID: preview.ID, Confirm: true, APIKey: geminiKey, aiSelection: gemini,
		privateSourceInput: privateSourceInput{Operation: "generate"}}
	w := request(disabled, a, "POST", root+"/ai/runs", "no-cloud-config", input)
	if w.Code != 503 || !strings.Contains(w.Body.String(), "cloud_ai_disabled") {
		t.Fatal("disabled cloud request did not fail closed")
	}
	local := input
	local.aiSelection, local.APIKey = aiSelection{}, ""
	expect(a, "POST", root+"/ai/runs", "no-local-fallback", local, 503, nil)
	changed := input
	changed.Confirm = false
	expect(a, "POST", root+"/ai/runs", "no-confirmation", changed, 422, nil)
	changed = input
	changed.Text += " revised"
	expect(a, "POST", root+"/ai/runs", "changed-text", changed, 409, nil)
	changed = input
	changed.Model = openai.Model
	expect(a, "POST", root+"/ai/runs", "changed-model", changed, 422, nil)
	changed = input
	changed.APIKey = ""
	expect(a, "POST", root+"/ai/runs", "missing-credential", changed, 422, nil)
	changed = input
	changed.aiSelection, changed.APIKey = openai, openAIKey
	expect(a, "PUT", preferences, "", map[string]string{"provider": openai.Provider}, 200, nil)
	expect(a, "POST", root+"/ai/runs", "changed-provider", changed, 409, nil)
	expect(a, "PUT", preferences, "", map[string]string{"provider": gemini.Provider}, 200, nil)
	expect(a, "POST", root+"/ai/runs", "changed-back-provider", input, 409, nil)
	expect(a, "POST", root+"/ai/preview", "", source, 200, &preview)
	input.PreviewID = preview.ID
	grant(b, root, gemini.Provider, false, 200)
	expect(a, "POST", root+"/ai/runs", "revoked-before", input, 403, nil)
	grant(b, root, gemini.Provider, true, 200)
	expect(a, "POST", root+"/ai/runs", "regranted-before", input, 409, nil)
	if cloud.calls.Load() != 0 {
		t.Fatal("an invalid or unconfirmed request reached the provider")
	}
	expect(a, "POST", "/me/ai/connection", "", map[string]string{"provider": gemini.Provider, "model": gemini.Model, "api_key": geminiKey}, 204, nil)
	expect(a, "POST", root+"/ai/preview", "", source, 200, &preview)
	input.PreviewID = preview.ID
	var first privateRunResult
	expect(a, "POST", root+"/ai/runs", "gemini-confirmed", input, 201, &first)
	expect(a, "POST", root+"/ai/runs", "gemini-confirmed", input, 409, nil)
	expect(a, "GET", "/ai/artifacts/"+first.ArtifactID, "", nil, 200, nil)
	expect(b, "GET", "/ai/artifacts/"+first.ArtifactID, "", nil, 404, nil)
	expect(outsider, "GET", root+"/ai/runs", "", nil, 404, nil)
	expect(a, "GET", root+"/ai/runs", "", nil, 200, nil)
	if body := expect(b, "GET", root+"/ai/runs", "", nil, 200, nil); strings.Contains(body, first.ArtifactID) {
		t.Fatal("counterparty saw a private artifact in history")
	}
	var sharing struct {
		Hash string `json:"projection_sha256"`
	}
	sharePath := "/ai/artifacts/" + first.ArtifactID + "/share"
	selections := []shareSelection{{Term: 0, Fields: []string{"description"}}}
	expect(a, "POST", sharePath, "", map[string]any{"selections": selections}, 200, &sharing)
	expect(b, "GET", "/ai/artifacts/"+first.ArtifactID, "", nil, 404, nil)
	expect(a, "POST", sharePath, "", map[string]any{"selections": selections, "confirm": true, "projection_sha256": sharing.Hash}, 200, nil)
	if body := expect(b, "GET", "/ai/artifacts/"+first.ArtifactID, "", nil, 200, nil); strings.Contains(body, "citations") || !strings.Contains(body, "synthetic checklist") {
		t.Fatal("sharing exposed fields outside the confirmed projection")
	}

	// Seed a private TXT import through the same document metadata writer used by the fixture.
	var documentID string
	if err := pool.QueryRow(ctx, `SELECT gen_random_uuid()::text`).Scan(&documentID); err != nil {
		t.Fatal(err)
	}
	original := []byte("Deliverable: Publish the second party checklist")
	objectKey := storage.BuildObjectKey(id, documentID)
	store[objectKey] = original
	if _, err := pool.Exec(ctx, `INSERT INTO public.documents(id,agreement_id,uploaded_by,original_filename,media_type,size_bytes,sha256,parser_status,parser_version,object_key)
		VALUES($1,$2,$3,'synthetic.txt','text/plain',$4,sha256($5::bytea),'READY',$6,$7)`,
		documentID, id, b, len(original), original, ai.DocumentParserVersion, objectKey); err != nil {
		t.Fatal(err)
	}
	doc := privateSourceInput{Operation: "extract", DocumentID: documentID}
	expect(a, "POST", root+"/ai/preview", "", map[string]string{"operation": "extract", "document_id": documentID, "provider": gemini.Provider, "model": gemini.Model}, 404, nil)
	expect(b, "POST", root+"/ai/preview", "", map[string]string{"operation": "extract", "document_id": documentID, "provider": openai.Provider, "model": openai.Model}, 200, &preview)
	var second privateRunResult
	expect(b, "POST", root+"/ai/runs", "openai-confirmed", aiRequest{PreviewID: preview.ID, Confirm: true, APIKey: openAIKey, aiSelection: openai, privateSourceInput: doc}, 201, &second)
	if len(second.Terms) != 1 || second.Terms[0].Citations[0].DocumentSHA256 == "" {
		t.Fatal("OpenAI artifact lacks a bound original document citation")
	}
	expect(a, "GET", "/ai/artifacts/"+second.ArtifactID, "", nil, 404, nil)
	if cloud.calls.Load() != 3 {
		t.Fatal("expected one connection check and exactly two confirmed inference calls")
	}
	for _, check := range []string{"consent", "membership"} {
		newID := createAgreement()
		newRoot := "/agreements/" + newID
		grant(a, newRoot, gemini.Provider, true, 200)
		grant(b, newRoot, gemini.Provider, true, 200)
		expect(a, "POST", newRoot+"/ai/preview", "", source, 200, &preview)
		input.PreviewID = preview.ID
		cloud.before = func(ctx context.Context, _, _ string) error {
			if check == "membership" {
				_, err := pool.Exec(ctx, `DELETE FROM public.memberships WHERE agreement_id=$1 AND user_id=$2`, newID, b)
				return err
			}
			return database.WithActor(ctx, pool, b, func(tx pgx.Tx) error {
				if err := lockCloudConsent(ctx, tx, newID, gemini.Provider); err != nil {
					return err
				}
				_, err := tx.Exec(ctx, `UPDATE public.agreement_ai_consents SET granted=false,revision=gen_random_uuid()
					WHERE agreement_id=$1 AND user_id=$2 AND provider=$3`, newID, b, gemini.Provider)
				return err
			})
		}
		body := expect(a, "POST", newRoot+"/ai/runs", "inflight-"+check, input, 409, nil)
		if strings.Contains(body, brief) {
			t.Fatal("an in-flight revocation exposed the output")
		}
	}
	var leaks, mutations, artifactsAfterRevocation bool
	if err := pool.QueryRow(ctx, `SELECT
		EXISTS(SELECT FROM (
			SELECT to_jsonb(p)::text AS payload FROM public.user_ai_preferences p WHERE user_id IN ($1,$2)
			UNION ALL SELECT to_jsonb(r)::text FROM public.ai_execution_runs r WHERE requester_id IN ($1,$2)
			UNION ALL SELECT to_jsonb(c)::text FROM public.agreement_ai_consents c WHERE user_id IN ($1,$2)
			UNION ALL SELECT to_jsonb(q)::text FROM public.user_ai_dispatch_limits q WHERE user_id IN ($1,$2)
			UNION ALL SELECT content::text FROM public.ai_generated_artifacts WHERE owner_id IN ($1,$2)
		) s WHERE strpos(payload,$3)>0 OR strpos(payload,$4)>0),
		(SELECT count(*) FROM public.versions WHERE agreement_id=$5)<>1 OR EXISTS(SELECT FROM public.terms WHERE agreement_id=$5)
			OR EXISTS(SELECT FROM public.obligations WHERE agreement_id=$5)
			OR EXISTS(SELECT FROM public.approvals WHERE agreement_id=$5),
		EXISTS(SELECT FROM public.ai_generated_artifacts WHERE owner_id=$1 AND agreement_id<>$5)`,
		a, b, geminiKey, openAIKey, id).Scan(&leaks, &mutations, &artifactsAfterRevocation); err != nil {
		t.Fatal(err)
	}
	if leaks || mutations || artifactsAfterRevocation || strings.Contains(logs.String(), geminiKey) || strings.Contains(logs.String(), openAIKey) {
		t.Fatal("credential leakage, a domain mutation, or result persistence after revoked consent was observed")
	}
	cloud.before = func(context.Context, string, string) error { return nil }
	for attempt := 0; attempt < 2; attempt++ {
		expect(a, "POST", "/me/ai/connection", "", map[string]string{"provider": gemini.Provider, "model": gemini.Model, "api_key": geminiKey}, 204, nil)
	}
	expect(a, "POST", "/me/ai/connection", "", map[string]string{"provider": gemini.Provider, "model": gemini.Model, "api_key": geminiKey}, 429, nil)
	if cloud.calls.Load() != 7 {
		t.Fatal("quota exhaustion reached the provider")
	}
}
