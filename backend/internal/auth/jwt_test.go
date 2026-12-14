package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/promiseledger/promiseledger/backend/internal/config"
)

func TestVerifyRS256ClaimsAndRejectsInvalidTokens(t *testing.T) {
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	const kid = "test-key"
	set := jwks{Keys: []jwk{{Kty: "RSA", Kid: kid, Alg: "RS256", Use: "sig", N: base64.RawURLEncoding.EncodeToString(private.PublicKey.N.Bytes()), E: base64.RawURLEncoding.EncodeToString([]byte{1, 0, 1})}}}
	encodedSet, err := json.Marshal(set)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{JWTIssuer: "https://project.example/auth/v1", JWKSURL: "https://jwks.example/keys", JWTAudience: "authenticated", JWTAlgorithms: []string{"RS256"}}
	verifier := NewVerifier(cfg)
	verifier.keys = NewKeySet(cfg.JWKSURL, &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Cache-Control": []string{"max-age=60"}}, Body: io.NopCloser(strings.NewReader(string(encodedSet))), Request: r}, nil
	})})
	valid := signTestToken(t, private, kid, cfg.JWTIssuer, cfg.JWTAudience, time.Now().Add(time.Minute))
	principal, err := verifier.Verify(t.Context(), valid)
	if err != nil {
		t.Fatalf("valid token rejected: %v", err)
	}
	if principal.UserID != "01234567-89ab-4cde-8fab-0123456789ab" {
		t.Fatalf("unexpected subject %q", principal.UserID)
	}

	tests := []struct{ name, token string }{
		{"expired", signTestToken(t, private, kid, cfg.JWTIssuer, cfg.JWTAudience, time.Now().Add(-time.Minute))},
		{"wrong issuer", signTestToken(t, private, kid, "https://attacker.example", cfg.JWTAudience, time.Now().Add(time.Minute))},
		{"wrong audience", signTestToken(t, private, kid, cfg.JWTIssuer, "other", time.Now().Add(time.Minute))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := verifier.Verify(t.Context(), tt.token); err == nil {
				t.Fatal("expected token rejection")
			}
		})
	}
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	badSignature := signTestToken(t, other, kid, cfg.JWTIssuer, cfg.JWTAudience, time.Now().Add(time.Minute))
	if _, err := verifier.Verify(t.Context(), badSignature); err == nil {
		t.Fatal("invalid signature accepted")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func signTestToken(t *testing.T, key *rsa.PrivateKey, kid, issuer, audience string, expiry time.Time) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims{RegisteredClaims: jwt.RegisteredClaims{Issuer: issuer, Subject: "01234567-89ab-4cde-8fab-0123456789ab", Audience: jwt.ClaimStrings{audience}, ExpiresAt: jwt.NewNumericDate(expiry), NotBefore: jwt.NewNumericDate(time.Now().Add(-time.Minute))}})
	token.Header["kid"] = kid
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}
