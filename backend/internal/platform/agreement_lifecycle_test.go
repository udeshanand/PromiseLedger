package platform

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/promiseledger/promiseledger/backend/internal/auth"
	"github.com/promiseledger/promiseledger/backend/internal/config"
	"github.com/promiseledger/promiseledger/backend/internal/database"
)

func TestPhase2InputValidationAndCanonicalHash(t *testing.T) {
	if !validID("123e4567-e89b-12d3-a456-426614174000") || validID("123e4567-e89b-12d3-a456-42661417400x") {
		t.Fatal("UUID validation failed")
	}
	term := termInput{StableTermKey: "milestone", Description: "Deliver synthetic demo", AcceptanceCriteria: []string{"Works"}, AmountMinor: 50000}
	if err := validateTerms([]termInput{term}); err != nil {
		t.Fatal(err)
	}
	if err := validateTerms([]termInput{term, term}); err == nil {
		t.Fatal("duplicate stable key accepted")
	}
	term.AmountMinor = -1
	if err := validateTerms([]termInput{term}); err == nil {
		t.Fatal("negative amount accepted")
	}
	term.AmountMinor = 50000
	first, hash1, err := canonicalContent("agreement", "client", "provider", []termInput{term})
	if err != nil {
		t.Fatal(err)
	}
	second, hash2, err := canonicalContent("agreement", "client", "provider", []termInput{term})
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) || hash1 != hash2 {
		t.Fatal("canonical content hash is unstable")
	}
	term.Description = "Changed"
	_, hash3, err := canonicalContent("agreement", "client", "provider", []termInput{term})
	if err != nil {
		t.Fatal(err)
	}
	if hash3 == hash1 {
		t.Fatal("changed term retained approval hash")
	}
}

func TestInvitationTokenDeterministicAndScoped(t *testing.T) {
	s := &Server{cfg: config.Config{InvitationTokenSecret: strings.Repeat("ab", 32)}}
	a, digest, err := s.inviteToken("actor-a", "agreement-a", "key-12345")
	if err != nil || len(a) != 64 || len(digest) != 32 {
		t.Fatalf("invalid token: %v", err)
	}
	b, _, err := s.inviteToken("actor-a", "agreement-a", "key-12345")
	if err != nil || a != b {
		t.Fatal("same invitation retry did not reproduce its token")
	}
	upper, _, err := s.inviteToken("actor-a", "AGREEMENT-A", "key-12345")
	if err != nil || upper != a {
		t.Fatal("UUID case changed invitation replay token")
	}
	for _, scope := range [][3]string{{"actor-b", "agreement-a", "key-12345"}, {"actor-a", "agreement-b", "key-12345"}, {"actor-a", "agreement-a", "key-other"}} {
		other, _, err := s.inviteToken(scope[0], scope[1], scope[2])
		if err != nil || other == a {
			t.Fatal("invitation token was not scoped")
		}
	}
}

func TestWriteRequiresValidIdempotencyKey(t *testing.T) {
	s := &Server{}
	for _, key := range []string{"", "short", " padded-key "} {
		r := httptest.NewRequest("POST", "/", nil)
		r.Header.Set("Idempotency-Key", key)
		_, err := s.transactWrite(r, "actor", "operation", map[string]string{}, nil)
		var failure apiFailure
		if !errors.As(err, &failure) || failure.status != 422 {
			t.Fatalf("key %q: %v", key, err)
		}
	}
}

func TestInviteChecksCurrentConfirmedAuthEmail(t *testing.T) {
	const id = "123e4567-e89b-12d3-a456-426614174000"
	var keySeen, tokenSeen bool
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		keySeen = r.Header.Get("apikey") == "public-test-key"
		tokenSeen = r.Header.Get("Authorization") == "Bearer synthetic-test-token"
		w := httptest.NewRecorder()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"` + id + `","email":"invitee@example.test","email_confirmed_at":"2026-11-30T00:00:00Z"}`))
		return w.Result(), nil
	})}
	s := &Server{cfg: config.Config{SupabaseURL: "https://auth.example.test", SupabasePublishableKey: "public-test-key"}, authClient: client}
	req := httptest.NewRequest("POST", "/api/v1/invites/redeem", strings.NewReader(""))
	req.Header.Set("Authorization", "Bearer synthetic-test-token")
	got, err := s.confirmedEmail(req, auth.Principal{UserID: id, Email: "invitee@example.test"})
	if err != nil || got != "invitee@example.test" || !keySeen || !tokenSeen {
		t.Fatalf("confirmed email check failed: email=%q err=%v headers=%v/%v", got, err, keySeen, tokenSeen)
	}
	_, err = s.confirmedEmail(req, auth.Principal{UserID: id, Email: "different@example.test"})
	if err == nil {
		t.Fatal("stale or impersonated JWT email accepted")
	}
	_, err = s.confirmedEmail(req.WithContext(context.Background()), auth.Principal{UserID: "different-user", Email: "invitee@example.test"})
	if err == nil {
		t.Fatal("mismatched Auth subject accepted")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestUnauthenticatedAgreementRoutesRejected(t *testing.T) {
	s := NewServer(config.Config{RequestTimeoutSec: 1, BodyLimitBytes: 4096}, nil, nil)
	for _, path := range []string{"/api/v1/agreements", "/api/v1/agreements/123e4567-e89b-12d3-a456-426614174000/versions"} {
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 401 {
			t.Fatalf("%s: got %d", path, w.Code)
		}
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/invites/redeem", nil))
	if w.Code != 401 {
		t.Fatalf("redeem: got %d", w.Code)
	}
}

func TestAgreementMembershipOnIsolatedPostgres(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not configured; Phase 2 PostgreSQL authorization check skipped")
	}
	if err := database.ValidateTestDatabaseURL(url); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = database.RunMigrations(ctx, pool); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	var creator, counterparty, unrelated, id string
	for _, target := range []*string{&creator, &counterparty, &unrelated} {
		if err = tx.QueryRow(ctx, `INSERT INTO public.profiles(id) VALUES(gen_random_uuid()) RETURNING id::text`).Scan(target); err != nil {
			t.Fatal(err)
		}
	}
	if err = tx.QueryRow(ctx, `INSERT INTO public.agreements(created_by,title) VALUES($1,'synthetic Phase 2 authorization test') RETURNING id::text`, creator).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'CLIENT'),($1,$3,'PROVIDER')`, id, creator, counterparty); err != nil {
		t.Fatal(err)
	}
	if party, e := member(ctx, tx, id, creator); e != nil || party != "CLIENT" {
		t.Fatalf("creator membership: %q %v", party, e)
	}
	if party, e := member(ctx, tx, id, counterparty); e != nil || party != "PROVIDER" {
		t.Fatalf("counterparty membership: %q %v", party, e)
	}
	var failure apiFailure
	if _, e := member(ctx, tx, id, unrelated); !errors.As(e, &failure) || failure.status != 404 {
		t.Fatalf("unrelated member was accepted: %v", e)
	}
	if _, e := locked(ctx, tx, id, unrelated); !errors.As(e, &failure) || failure.status != 404 {
		t.Fatalf("unrelated agreement lock was accepted: %v", e)
	}
}

// A fixture-only signed identity exercises the same HTTP authorization path
// against an existing synthetic agreement without writing to the shared DB.
func TestUnrelatedFixtureReadOnlyAgainstMVP(t *testing.T) {
	url, id := os.Getenv("PHASE2_READONLY_DATABASE_URL"), os.Getenv("PHASE2_AGREEMENT_ID")
	if url == "" || id == "" {
		t.Skip("read-only Phase 2 fixture environment is not configured")
	}
	if !validID(id) {
		t.Fatal("invalid fixture agreement ID")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	secret := strings.Repeat("fixture-only-secret-", 3)
	cfg := config.Config{JWTIssuer: "https://fixture.invalid/auth/v1", JWKSURL: "https://fixture.invalid/jwks", JWTAudience: "authenticated", JWTAlgorithms: []string{"HS256"}, JWTHS256Secret: secret, RequestTimeoutSec: 10, BodyLimitBytes: 4096}
	s := NewServer(cfg, pool, nil)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"iss": cfg.JWTIssuer, "aud": cfg.JWTAudience, "sub": "f9c5cb9d-54f4-4c63-8a43-d8f9e7cc5d53", "exp": time.Now().Add(time.Minute).Unix()})
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/v1/agreements/" + id, "/api/v1/agreements/" + id + "/versions"} {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("Authorization", "Bearer "+signed)
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, req)
		if w.Code != 404 {
			t.Fatalf("unrelated fixture %s: got HTTP %d", path, w.Code)
		}
	}
}
