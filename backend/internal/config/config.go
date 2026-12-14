package config

import (
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	Environment            string
	Mode                   string
	Port                   string
	DatabaseURL            string
	MigrationDatabaseURL   string
	SupabaseURL            string
	SupabasePublishableKey string
	JWTAudience            string
	JWTIssuer              string
	JWKSURL                string
	JWTAlgorithms          []string
	JWTHS256Secret         string
	CORSOrigins            []string
	RequestTimeoutSec      int
	BodyLimitBytes         int64
	LogLevel               string
	StorageBackendKey      string
	InvitationTokenSecret  string
	StorageBucket          string
	OllamaEnabled          bool
	ByokEnabled            bool
	ByokTimeoutSec         int
	PrivateAIEnabled       bool
	PDFPython              string
	OllamaBaseURL          string
	OllamaModel            string
}

func Load() (Config, error) { return LoadFrom(os.LookupEnv) }

func loopbackURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Hostname() == "127.0.0.1" || u.Hostname() == "::1")
}

func loopbackDatabase(raw string) bool {
	if !loopbackURL(raw) {
		return false
	}
	cfg, err := pgxpool.ParseConfig(raw)
	if err != nil || (cfg.ConnConfig.Host != "127.0.0.1" && cfg.ConnConfig.Host != "::1") {
		return false
	}
	for _, fallback := range cfg.ConnConfig.Fallbacks {
		if fallback.Host != "127.0.0.1" && fallback.Host != "::1" {
			return false
		}
	}
	return true
}

var supabaseProjectRef = regexp.MustCompile(`^[a-z0-9]{20}$`)
var supabaseSessionPooler = regexp.MustCompile(`^aws-[0-9]+-[a-z0-9-]+\.pooler\.supabase\.com$`)

func hostedPrivateDevelopment(projectRef, supabaseURL, databaseURL string) bool {
	if !supabaseProjectRef.MatchString(projectRef) || supabaseURL != "https://"+projectRef+".supabase.co" {
		return false
	}
	u, err := url.Parse(databaseURL)
	if err != nil || (u.Scheme != "postgresql" && u.Scheme != "postgres") || u.User == nil ||
		u.User.Username() != "postgres."+projectRef || !supabaseSessionPooler.MatchString(u.Hostname()) ||
		u.Port() != "5432" || u.Path != "/postgres" || u.Fragment != "" {
		return false
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil || query.Get("sslmode") != "verify-full" || query.Get("sslrootcert") == "" {
		return false
	}
	for name, values := range query {
		if len(values) != 1 || (name != "sslmode" && name != "sslrootcert" && (name != "sslcertmode" || values[0] != "disable")) {
			return false
		}
	}
	return true
}

func productionDatabase(raw, supabaseURL string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.User == nil || u.Hostname() == "" || u.Fragment != "" {
		return false
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil || query.Get("sslmode") != "verify-full" || !filepath.IsAbs(query.Get("sslrootcert")) {
		return false
	}
	for name, entries := range query {
		if len(entries) != 1 || (name != "sslmode" && name != "sslrootcert" && (name != "sslcertmode" || entries[0] != "disable")) {
			return false
		}
	}
	if supabaseSessionPooler.MatchString(u.Hostname()) {
		projectURL, err := url.Parse(supabaseURL)
		if err != nil || u.Port() != "5432" || u.Path != "/postgres" {
			return false
		}
		ref := strings.TrimSuffix(projectURL.Hostname(), ".supabase.co")
		if !supabaseProjectRef.MatchString(ref) || projectURL.Hostname() != ref+".supabase.co" || u.User.Username() != "promiseledger_runtime."+ref {
			return false
		}
	}
	parsed, err := pgxpool.ParseConfig(raw)
	if err != nil {
		return false
	}
	conn := parsed.ConnConfig
	return conn.Host == u.Hostname() && len(conn.Fallbacks) == 0 && conn.TLSConfig != nil &&
		!conn.TLSConfig.InsecureSkipVerify && conn.TLSConfig.ServerName == u.Hostname() &&
		strings.SplitN(conn.User, ".", 2)[0] == "promiseledger_runtime"
}

func LoadFrom(get func(string) (string, bool)) (Config, error) {
	value := func(key, fallback string) string {
		if v, ok := get(key); ok {
			return strings.TrimSpace(v)
		}
		return fallback
	}

	c := Config{
		Environment:            value("APP_ENV", "development"),
		Mode:                   value("APP_MODE", "local"),
		Port:                   value("PORT", "8080"),
		DatabaseURL:            value("DATABASE_URL", ""),
		MigrationDatabaseURL:   value("MIGRATION_DATABASE_URL", ""),
		SupabaseURL:            strings.TrimRight(value("SUPABASE_URL", ""), "/"),
		SupabasePublishableKey: value("SUPABASE_PUBLISHABLE_KEY", ""),
		JWTAudience:            value("SUPABASE_JWT_AUDIENCE", "authenticated"),
		RequestTimeoutSec:      15,
		BodyLimitBytes:         1 << 20,
		LogLevel:               strings.ToLower(value("LOG_LEVEL", "info")),
		StorageBackendKey:      value("SUPABASE_STORAGE_BACKEND_KEY", ""),
		InvitationTokenSecret:  value("INVITATION_TOKEN_SECRET", ""),
		StorageBucket:          value("SUPABASE_STORAGE_BUCKET", "promiseledger-private"),
		OllamaBaseURL:          strings.TrimRight(value("OLLAMA_BASE_URL", "http://127.0.0.1:11434"), "/"),
		OllamaModel:            value("OLLAMA_MODEL", "qwen2.5:3b"),
		PDFPython:              value("AI_PDF_PYTHON", ""),
	}
	var boolErr error
	if c.OllamaEnabled, boolErr = parseBool(value("AI_OLLAMA_ENABLED", "false")); boolErr != nil {
		return Config{}, errors.New("AI_OLLAMA_ENABLED must be true or false")
	}
	if c.ByokEnabled, boolErr = parseBool(value("AI_BYOK_ENABLED", "false")); boolErr != nil {
		return Config{}, errors.New("AI_BYOK_ENABLED must be true or false")
	}
	if c.PrivateAIEnabled, boolErr = parseBool(value("AI_PRIVATE_ENABLED", "false")); boolErr != nil {
		return Config{}, errors.New("AI_PRIVATE_ENABLED must be true or false")
	}
	if c.ByokEnabled && !c.PrivateAIEnabled {
		return Config{}, errors.New("AI_BYOK_ENABLED requires AI_PRIVATE_ENABLED")
	}
	c.ByokTimeoutSec, boolErr = strconv.Atoi(value("AI_BYOK_TIMEOUT_SECONDS", "12"))
	if boolErr != nil || c.ByokTimeoutSec < 1 || c.ByokTimeoutSec > 45 {
		return Config{}, errors.New("AI_BYOK_TIMEOUT_SECONDS must be between 1 and 45")
	}
	if c.PrivateAIEnabled && c.Environment != "production" {
		projectRef := value("AI_PRIVATE_HOSTED_PROJECT_REF", "")
		isolated := projectRef == "" && loopbackURL(c.SupabaseURL) && loopbackDatabase(c.DatabaseURL)
		if c.Environment != "development" || c.Mode != "local" ||
			(!isolated && !hostedPrivateDevelopment(projectRef, c.SupabaseURL, c.DatabaseURL)) {
			return Config{}, errors.New("private AI requires local development and either loopback services or the explicitly configured hosted Supabase development project with verify-full")
		}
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
	if c.InvitationTokenSecret != "" {
		secret, err := hex.DecodeString(c.InvitationTokenSecret)
		if err != nil || len(secret) != 32 {
			return Config{}, errors.New("INVITATION_TOKEN_SECRET must be 32 random bytes encoded as hex")
		}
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
		if !local && sslmode != "require" && sslmode != "verify-ca" && sslmode != "verify-full" {
			return Config{}, fmt.Errorf("%s must use sslmode=require or stronger for non-local connections", name)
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
				return Config{}, errors.New("SUPABASE_JWT_ALLOWED_ALGORITHMS contains an unsupported algorithm")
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
			if err != nil || u.Hostname() == "" || strings.Contains(u.Host, "*") || u.User != nil || (u.Scheme != "https" && !(c.Environment != "production" && u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"))) || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(origin, "#") {
				return Config{}, errors.New("CORS_ALLOWED_ORIGINS must contain exact origins without paths, queries, or fragments")
			}
			c.CORSOrigins = append(c.CORSOrigins, origin)
		}
	}
	if c.Environment == "production" {
		if c.Mode != "cloud" || c.SupabaseURL == "" || len(c.CORSOrigins) == 0 || c.InvitationTokenSecret == "" ||
			c.SupabasePublishableKey == "" || c.StorageBackendKey == "" || c.StorageBucket == "" {
			return Config{}, errors.New("production requires cloud mode, Supabase Auth and Storage configuration, exact CORS origins, and an invitation signing secret")
		}
		if c.MigrationDatabaseURL != "" || !productionDatabase(c.DatabaseURL, c.SupabaseURL) {
			return Config{}, errors.New("production requires a restricted runtime database URL with an explicit CA and verify-full; use separate migration configuration")
		}
		for _, alg := range c.JWTAlgorithms {
			if alg == "HS256" {
				return Config{}, errors.New("production requires asymmetric Supabase JWT verification")
			}
		}
		if c.PrivateAIEnabled && !filepath.IsAbs(c.PDFPython) {
			return Config{}, errors.New("production private documents require an absolute AI_PDF_PYTHON path")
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
