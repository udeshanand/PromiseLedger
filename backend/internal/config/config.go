package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Environment          string
	Mode                 string
	Port                 string
	DatabaseURL          string
	MigrationDatabaseURL string
	SupabaseURL          string
	JWTAudience          string
	JWTIssuer            string
	JWKSURL              string
	JWTAlgorithms        []string
	JWTHS256Secret       string
	CORSOrigins          []string
	RequestTimeoutSec    int
	BodyLimitBytes       int64
	LogLevel             string
	StorageBackendKey    string
	StorageBucket        string
	OllamaEnabled        bool
	ByokEnabled          bool
	OllamaBaseURL        string
	OllamaModel          string
}

func Load() (Config, error) { return LoadFrom(os.LookupEnv) }

func LoadFrom(get func(string) (string, bool)) (Config, error) {
	value := func(key, fallback string) string {
		if v, ok := get(key); ok {
			return strings.TrimSpace(v)
		}
		return fallback
	}

	c := Config{
		Environment:          value("APP_ENV", "development"),
		Mode:                 value("APP_MODE", "local"),
		Port:                 value("PORT", "8080"),
		DatabaseURL:          value("DATABASE_URL", ""),
		MigrationDatabaseURL: value("MIGRATION_DATABASE_URL", ""),
		SupabaseURL:          strings.TrimRight(value("SUPABASE_URL", ""), "/"),
		JWTAudience:          value("SUPABASE_JWT_AUDIENCE", "authenticated"),
		RequestTimeoutSec:    15,
		BodyLimitBytes:       1 << 20,
		LogLevel:             strings.ToLower(value("LOG_LEVEL", "info")),
		StorageBackendKey:    value("SUPABASE_STORAGE_BACKEND_KEY", ""),
		StorageBucket:        value("SUPABASE_STORAGE_BUCKET", "promiseledger-private"),
		OllamaBaseURL:        strings.TrimRight(value("OLLAMA_BASE_URL", "http://127.0.0.1:11434"), "/"),
		OllamaModel:          value("OLLAMA_MODEL", "qwen2.5:3b"),
	}
	var boolErr error
	if c.OllamaEnabled, boolErr = parseBool(value("AI_OLLAMA_ENABLED", "false")); boolErr != nil {
		return Config{}, errors.New("AI_OLLAMA_ENABLED must be true or false")
	}
	if c.ByokEnabled, boolErr = parseBool(value("AI_BYOK_ENABLED", "false")); boolErr != nil {
		return Config{}, errors.New("AI_BYOK_ENABLED must be true or false")
	}
	if raw := value("REQUEST_TIMEOUT_SECONDS", "15"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 120 {
			return Config{}, errors.New("REQUEST_TIMEOUT_SECONDS must be between 1 and 120")
		}
		c.RequestTimeoutSec = n
	}
	if raw := value("REQUEST_BODY_LIMIT_BYTES", "1048576"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n < 1024 || n > 10<<20 {
			return Config{}, errors.New("REQUEST_BODY_LIMIT_BYTES must be between 1024 and 10485760")
		}
		c.BodyLimitBytes = n
	}

	if c.Environment != "development" && c.Environment != "test" && c.Environment != "production" {
		return Config{}, errors.New("APP_ENV must be development, test, or production")
	}
	if c.Mode != "local" && c.Mode != "cloud" {
		return Config{}, errors.New("APP_MODE must be local or cloud")
	}
	if c.Mode == "cloud" && c.OllamaEnabled {
		return Config{}, errors.New("Ollama must be disabled in cloud mode")
	}
	if c.OllamaEnabled {
		u, parseErr := url.Parse(c.OllamaBaseURL)
		if parseErr != nil || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") || !(strings.EqualFold(u.Hostname(), "localhost") || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1") {
			return Config{}, errors.New("enabled Ollama endpoint must be a loopback URL")
		}
		if c.OllamaModel == "" {
			return Config{}, errors.New("OLLAMA_MODEL is required when local inference is enabled")
		}
	}
	port, err := strconv.Atoi(c.Port)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, errors.New("PORT must be a valid TCP port")
	}
	if c.LogLevel != "debug" && c.LogLevel != "info" && c.LogLevel != "warn" && c.LogLevel != "error" {
		return Config{}, errors.New("LOG_LEVEL must be debug, info, warn, or error")
	}

	for name, databaseURL := range map[string]string{"DATABASE_URL": c.DatabaseURL, "MIGRATION_DATABASE_URL": c.MigrationDatabaseURL} {
		if databaseURL == "" {
			continue
		}
		u, err := url.Parse(databaseURL)
		if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
			return Config{}, fmt.Errorf("%s must be a PostgreSQL URL", name)
		}
		sslmode := u.Query().Get("sslmode")
		local := strings.EqualFold(u.Hostname(), "localhost") || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"
		if (!local || c.Environment == "production") && sslmode != "verify-full" {
			return Config{}, fmt.Errorf("%s must use sslmode=verify-full for non-local connections", name)
		}
	}
	if c.SupabaseURL != "" {
		u, err := url.Parse(c.SupabaseURL)
		if err != nil || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && !(c.Environment != "production" && u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"))) {
			return Config{}, errors.New("SUPABASE_URL must be HTTPS (HTTP localhost is allowed outside production)")
		}
		c.JWTIssuer = c.SupabaseURL + "/auth/v1"
		c.JWKSURL = c.JWTIssuer + "/.well-known/jwks.json"
	}
	if raw := value("SUPABASE_JWT_ALLOWED_ALGORITHMS", "ES256,RS256"); raw != "" {
		for _, alg := range strings.Split(raw, ",") {
			alg = strings.TrimSpace(alg)
			if alg != "ES256" && alg != "RS256" && alg != "HS256" {
				return Config{}, fmt.Errorf("unsupported JWT algorithm %q", alg)
			}
			c.JWTAlgorithms = append(c.JWTAlgorithms, alg)
		}
	}
	if len(c.JWTAlgorithms) == 0 {
		return Config{}, errors.New("SUPABASE_JWT_ALLOWED_ALGORITHMS must contain at least one supported algorithm")
	}
	c.JWTHS256Secret = value("SUPABASE_JWT_HS256_SECRET", "")
	for _, alg := range c.JWTAlgorithms {
		if alg == "HS256" && len(c.JWTHS256Secret) < 32 {
			return Config{}, errors.New("SUPABASE_JWT_HS256_SECRET must be at least 32 bytes when HS256 is allowed")
		}
	}
	if raw := value("CORS_ALLOWED_ORIGINS", ""); raw != "" {
		for _, origin := range strings.Split(raw, ",") {
			origin = strings.TrimSpace(origin)
			u, err := url.Parse(origin)
			if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && !(c.Environment != "production" && u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"))) || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
				return Config{}, fmt.Errorf("CORS origin %q must be an exact origin without path, query, or fragment", origin)
			}
			c.CORSOrigins = append(c.CORSOrigins, origin)
		}
	}
	if c.Environment == "production" {
		if c.DatabaseURL == "" || c.SupabaseURL == "" || len(c.CORSOrigins) == 0 {
			return Config{}, errors.New("production requires DATABASE_URL, SUPABASE_URL, and CORS_ALLOWED_ORIGINS")
		}
	}
	return c, nil
}

func parseBool(value string) (bool, error) {
	if value == "true" {
		return true, nil
	}
	if value == "false" {
		return false, nil
	}
	return false, errors.New("invalid boolean")
}
