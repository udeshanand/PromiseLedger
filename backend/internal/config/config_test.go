package config

import (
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
		{"APP_ENV": "production", "DATABASE_URL": "postgres://user:pass@db.example.com/postgres?sslmode=require"},
		{"APP_ENV": "production"},
		{"SUPABASE_JWT_ALLOWED_ALGORITHMS": "none"},
		{"SUPABASE_JWT_ALLOWED_ALGORITHMS": "HS256"},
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

func TestLoadSupabaseIssuer(t *testing.T) {
	c, err := LoadFrom(env(map[string]string{"SUPABASE_URL": "https://project.supabase.co/", "CORS_ALLOWED_ORIGINS": "https://app.example.com"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.JWTIssuer != "https://project.supabase.co/auth/v1" || c.JWKSURL != "https://project.supabase.co/auth/v1/.well-known/jwks.json" {
		t.Fatalf("unexpected auth endpoints: %+v", c)
	}
}
