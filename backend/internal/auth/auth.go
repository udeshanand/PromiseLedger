package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/promiseledger/promiseledger/backend/internal/config"
)

type Principal struct {
	UserID        string
	Email         string
	EmailVerified bool
}
type claims struct {
	Email         string         `json:"email"`
	EmailVerified bool           `json:"email_verified"`
	AppMetadata   map[string]any `json:"app_metadata"`
	jwt.RegisteredClaims
}
type contextKey struct{}

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(contextKey{}).(Principal)
	return p, ok
}

type Verifier struct {
	cfg  config.Config
	keys *KeySet
}

func NewVerifier(cfg config.Config) *Verifier {
	return &Verifier{cfg: cfg, keys: NewKeySet(cfg.JWKSURL, nil)}
}

func (v *Verifier) Verify(ctx context.Context, raw string) (Principal, error) {
	if v.cfg.JWTIssuer == "" || v.cfg.JWKSURL == "" {
		return Principal{}, errors.New("authentication is not configured")
	}
	if strings.Contains(raw, " ") || len(raw) > 16<<10 {
		return Principal{}, errors.New("invalid bearer token")
	}
	c := &claims{}
	parser := jwt.NewParser(jwt.WithValidMethods(v.cfg.JWTAlgorithms), jwt.WithIssuer(v.cfg.JWTIssuer), jwt.WithAudience(v.cfg.JWTAudience), jwt.WithExpirationRequired(), jwt.WithLeeway(30*time.Second))
	token, err := parser.ParseWithClaims(raw, c, func(t *jwt.Token) (any, error) {
		alg, ok := t.Method.(*jwt.SigningMethodHMAC)
		if ok {
			if alg.Alg() != "HS256" || !contains(v.cfg.JWTAlgorithms, "HS256") || len(v.cfg.JWTHS256Secret) < 32 {
				return nil, errors.New("unsupported signing algorithm")
			}
			return []byte(v.cfg.JWTHS256Secret), nil
		}
		kid, _ := t.Header["kid"].(string)
		if kid == "" {
			return nil, errors.New("missing signing key identifier")
		}
		key, err := v.keys.Key(ctx, kid, t.Method.Alg())
		if err != nil {
			return nil, err
		}
		switch t.Method.Alg() {
		case "RS256":
			if _, ok := key.(*rsa.PublicKey); !ok {
				return nil, errors.New("signing key type mismatch")
			}
		case "ES256":
			if _, ok := key.(*ecdsa.PublicKey); !ok {
				return nil, errors.New("signing key type mismatch")
			}
		default:
			return nil, errors.New("unsupported signing algorithm")
		}
		return key, nil
	})
	if err != nil || token == nil || !token.Valid {
		return Principal{}, errors.New("invalid bearer token")
	}
	if !uuidPattern.MatchString(c.Subject) {
		return Principal{}, errors.New("invalid bearer subject")
	}
	if c.Email != "" && !c.EmailVerified { /* email is informational; invitation flow must require verified status */
	}
	return Principal{UserID: strings.ToLower(c.Subject), Email: c.Email, EmailVerified: c.EmailVerified}, nil
}

func contains(items []string, target string) bool {
	for _, v := range items {
		if v == target {
			return true
		}
	}
	return false
}

func (v *Verifier) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.SplitN(r.Header.Get("Authorization"), " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			writeAuthError(w, http.StatusUnauthorized, "unauthenticated")
			return
		}
		p, err := v.Verify(r.Context(), strings.TrimSpace(parts[1]))
		if err != nil {
			if v.cfg.JWKSURL == "" {
				writeAuthError(w, http.StatusServiceUnavailable, "auth_unavailable")
			} else {
				writeAuthError(w, http.StatusUnauthorized, "unauthenticated")
			}
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, p)))
	})
}

func writeAuthError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	requestID := w.Header().Get("X-Request-ID")
	body, _ := json.Marshal(map[string]string{"code": code, "message": "Request could not be authenticated.", "request_id": requestID})
	_, _ = w.Write(append(body, '\n'))
}
