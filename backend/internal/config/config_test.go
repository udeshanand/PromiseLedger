package config

import (
	"encoding/pem"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func env(values map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) { v, ok := values[k]; return v, ok }
}

func TestLoadDefaults(t *testing.T) {
	c, err := LoadFrom(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "8080" || c.JWTAudience != "authenticated" || c.BodyLimitBytes != 1<<20 {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestLoadRejectsUnsafeConfiguration(t *testing.T) {
	tests := []map[string]string{
		{"PORT": "0"},
		{"CORS_ALLOWED_ORIGINS": "*"},
		{"CORS_ALLOWED_ORIGINS": "https://example.com/path"},
		{"APP_ENV": "production", "SUPABASE_URL": "http://localhost:54321"},
		{"DATABASE_URL": "postgres://user:pass@db.example.com/postgres?sslmode=disable"},
		{"DATABASE_URL": "postgres://user:pass@db.example.com/postgres?sslmode=allow"},
		{"DATABASE_URL": "postgres://user:pass@db.example.com/postgres?sslmode=prefer"},
		{"DATABASE_URL": "postgres://user:pass@db.example.com/postgres"},
		{"MIGRATION_DATABASE_URL": "postgres://user:pass@db.example.com/postgres?sslmode=disable"},
		{"APP_ENV": "production"},
		{"SUPABASE_JWT_ALLOWED_ALGORITHMS": "none"},
		{"SUPABASE_JWT_ALLOWED_ALGORITHMS": "HS256"},
		{"INVITATION_TOKEN_SECRET": "short"},
		{"APP_MODE": "cloud", "AI_OLLAMA_ENABLED": "true"},
		{"AI_OLLAMA_ENABLED": "true", "OLLAMA_BASE_URL": "http://192.168.1.2:11434"},
		{"AI_OLLAMA_ENABLED": "sometimes"},
	}
	for i, values := range tests {
		t.Run(strings.Join([]string{"case", string(rune('A' + i))}, "-"), func(t *testing.T) {
			if _, err := LoadFrom(env(values)); err == nil {
				t.Fatalf("expected config rejection for %#v", values)
			}
		})
	}
}

func TestLoadAllowsEncryptedRemoteDatabases(t *testing.T) {
	for _, mode := range []string{"require", "verify-ca", "verify-full"} {
		t.Run(mode, func(t *testing.T) {
			url := "postgres://user:pass@db.example.com/postgres?sslmode=" + mode
			c, err := LoadFrom(env(map[string]string{
				"SUPABASE_URL":         "https://project.supabase.co",
				"CORS_ALLOWED_ORIGINS": "https://app.example.com",
				"DATABASE_URL":         url, "MIGRATION_DATABASE_URL": url,
			}))
			if err != nil || c.DatabaseURL != url || c.MigrationDatabaseURL != url {
				t.Fatalf("encrypted remote URLs rejected: %v", err)
			}
		})
	}
}

func TestLoadSupabaseIssuer(t *testing.T) {
	c, err := LoadFrom(env(map[string]string{"SUPABASE_URL": "https://project.supabase.co/", "CORS_ALLOWED_ORIGINS": "https://app.example.com"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.JWTIssuer != "https://project.supabase.co/auth/v1" || c.JWKSURL != "https://project.supabase.co/auth/v1/.well-known/jwks.json" {
		t.Fatalf("unexpected auth endpoints: %+v", c)
	}
}

func TestProductionRequiresRestrictedVerifyFull(t *testing.T) {
	fixture := httptest.NewTLSServer(http.NotFoundHandler())
	defer fixture.Close()
	ca := filepath.Join(t.TempDir(), "root.crt")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: fixture.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	const ref = "abcdefghijklmnopqrst"
	tls := url.Values{"sslmode": {"verify-full"}, "sslrootcert": {ca}}
	dsn := "postgresql://promiseledger_runtime." + ref + "@aws-0-ap-south-1.pooler.supabase.com:5432/postgres?" + tls.Encode()
	settings := map[string]string{
		"APP_ENV": "production", "APP_MODE": "cloud", "DATABASE_URL": dsn,
		"SUPABASE_URL": "https://" + ref + ".supabase.co", "SUPABASE_PUBLISHABLE_KEY": "fixture-public",
		"SUPABASE_STORAGE_BACKEND_KEY": "fixture-private", "CORS_ALLOWED_ORIGINS": "https://app.example.test",
		"INVITATION_TOKEN_SECRET": strings.Repeat("ab", 32), "AI_PRIVATE_ENABLED": "true", "AI_PDF_PYTHON": ca,
	}
	if c, err := LoadFrom(env(settings)); err != nil || !c.PrivateAIEnabled || c.ByokEnabled || c.OllamaEnabled {
		t.Fatalf("valid production configuration was rejected: %v", err)
	}
	for _, tc := range []struct{ key, value string }{
		{"DATABASE_URL", strings.Replace(dsn, "verify-full", "require", 1)},
		{"DATABASE_URL", dsn + "&sslmode=disable"},
		{"DATABASE_URL", dsn + "&host=127.0.0.1"},
		{"DATABASE_URL", strings.Replace(dsn, "promiseledger_runtime.", "postgres.", 1)},
		{"DATABASE_URL", strings.Replace(dsn, ":5432", ":6543", 1)},
		{"SUPABASE_URL", "https://abcdefghijklmnopqrsu.supabase.co"},
		{"MIGRATION_DATABASE_URL", dsn},
		{"CORS_ALLOWED_ORIGINS", "https://*.example.test"},
		{"AI_OLLAMA_ENABLED", "true"},
	} {
		candidate := maps.Clone(settings)
		candidate[tc.key] = tc.value
		if _, err := LoadFrom(env(candidate)); err == nil {
			t.Errorf("production accepted an unsafe test value for %s", tc.key)
		}
	}
}

func TestPrivateAIRequiresIsolatedLocalTarget(t *testing.T) {
	settings := map[string]string{
		"AI_PRIVATE_ENABLED": "true",
		"SUPABASE_URL":       "http://127.0.0.1:54321",
		"DATABASE_URL":       "postgres://synthetic@127.0.0.1:55433/synthetic?sslmode=disable",
	}
	c, err := LoadFrom(env(settings))
	if err != nil || !c.PrivateAIEnabled {
		t.Fatalf("isolated private AI configuration failed: %v", err)
	}
	settings["DATABASE_URL"] += "&host=example.invalid"
	if _, err := LoadFrom(env(settings)); err == nil {
		t.Fatal("private AI accepted a nonlocal resolved PostgreSQL target")
	}
}

func TestPrivateAIHostedDevelopmentGate(t *testing.T) {
	const ref = "abcdefghijklmnopqrst"
	const db = "postgres://postgres." + ref + "@aws-0-ap-south-1.pooler.supabase.com:5432/postgres?sslmode=verify-full&sslrootcert=ca.crt"
	tests := []struct {
		name, key, value string
	}{
		{"no opt-in", "AI_PRIVATE_HOSTED_PROJECT_REF", ""},
		{"different project", "SUPABASE_URL", "https://abcdefghijklmnopqrsu.supabase.co"},
		{"different pooler tenant", "DATABASE_URL", strings.Replace(db, ref, "abcdefghijklmnopqrsu", 1)},
		{"non-Supabase database", "DATABASE_URL", strings.Replace(db, "pooler.supabase.com", "example.invalid", 1)},
		{"transaction pooler", "DATABASE_URL", strings.Replace(db, ":5432", ":6543", 1)},
		{"weaker TLS", "DATABASE_URL", strings.Replace(db, "verify-full", "require", 1)},
		{"missing CA", "DATABASE_URL", strings.Replace(db, "&sslrootcert=ca.crt", "", 1)},
		{"host override", "DATABASE_URL", db + "&host=127.0.0.1"},
		{"TLS override", "DATABASE_URL", db + "&sslmode=require"},
		{"production", "APP_ENV", "production"},
		{"cloud", "APP_MODE", "cloud"},
		{"invalid BYOK timeout", "AI_BYOK_TIMEOUT_SECONDS", "0"},
	}
	settings := map[string]string{
		"AI_PRIVATE_ENABLED": "true", "AI_PRIVATE_HOSTED_PROJECT_REF": ref,
		"SUPABASE_URL": "https://" + ref + ".supabase.co", "DATABASE_URL": db,
		"CORS_ALLOWED_ORIGINS": "http://localhost:3000",
	}
	if cfg, err := LoadFrom(env(settings)); err != nil || !cfg.PrivateAIEnabled || cfg.ByokEnabled {
		t.Fatalf("explicit hosted development configuration was rejected: %v", err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			caseSettings := maps.Clone(settings)
			caseSettings[tt.key] = tt.value
			if _, err := LoadFrom(env(caseSettings)); err == nil {
				t.Fatal("unsafe hosted private AI configuration was accepted")
			}
		})
	}
	settings["AI_BYOK_ENABLED"] = "true"
	if cfg, err := LoadFrom(env(settings)); err != nil || !cfg.ByokEnabled || cfg.ByokTimeoutSec != 12 {
		t.Fatalf("explicit local BYOK with the verified hosted development datastore failed: %v", err)
	}
	if _, err := LoadFrom(env(map[string]string{"AI_BYOK_ENABLED": "true"})); err == nil {
		t.Fatal("BYOK was accepted without the private workspace")
	}
}
