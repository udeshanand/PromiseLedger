package platform

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/promiseledger/promiseledger/backend/internal/ai"
	"github.com/promiseledger/promiseledger/backend/internal/auth"
	"github.com/promiseledger/promiseledger/backend/internal/config"
	"github.com/promiseledger/promiseledger/backend/internal/database"
	"github.com/promiseledger/promiseledger/backend/internal/storage"
)

type Server struct {
	cfg         config.Config
	pool        *pgxpool.Pool
	logger      *slog.Logger
	verifier    *auth.Verifier
	objectStore storage.ObjectStore
	authClient  *http.Client
	ai          *ai.Service
	cloud       cloudAI
	cloudRuns   *ai.Service
	handler     http.Handler
}
type requestIDKey struct{}
type errorEnvelope struct {
	Code        string            `json:"code"`
	Message     string            `json:"message"`
	RequestID   string            `json:"request_id"`
	FieldErrors map[string]string `json:"field_errors,omitempty"`
}
type profileResponse struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
}

func NewServer(cfg config.Config, pool *pgxpool.Pool, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	s := &Server{cfg: cfg, pool: pool, logger: logger, verifier: auth.NewVerifier(cfg), authClient: &http.Client{
		Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	s.ai = localAI(cfg)
	if cfg.ByokEnabled && cfg.PrivateAIEnabled {
		timeout := time.Duration(cfg.ByokTimeoutSec) * time.Second
		if timeout <= 0 {
			timeout = 12 * time.Second
		}
		s.cloud, s.cloudRuns = ai.NewCloud(timeout), ai.NewService(nil, "")
	}
	if cfg.StorageBackendKey != "" && cfg.SupabaseURL != "" {
		s.objectStore = storage.Supabase{BaseURL: cfg.SupabaseURL, BackendKey: cfg.StorageBackendKey, Bucket: cfg.StorageBucket}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", s.live)
	mux.HandleFunc("GET /health/ready", s.ready)
	mux.Handle("GET /api/v1/me", s.verifier.Middleware(http.HandlerFunc(s.me)))
	s.registerAgreementRoutes(mux)
	s.registerPhase3Routes(mux)
	s.registerAIRoutes(mux)
	if cfg.PrivateAIEnabled {
		s.registerPrivateAIRoutes(mux)
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, http.StatusNotFound, "not_found", "Resource not found.", nil)
	})
	s.handler = s.middleware(mux)
	return s
}
func (s *Server) Handler() http.Handler { return s.handler }

func (s *Server) live(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if s.pool == nil {
		writeError(w, r, http.StatusServiceUnavailable, "not_ready", "Essential dependency unavailable.", nil)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.pool.Ping(ctx); err != nil {
		writeError(w, r, http.StatusServiceUnavailable, "not_ready", "Essential dependency unavailable.", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	if s.pool == nil {
		writeError(w, r, http.StatusServiceUnavailable, "not_ready", "Essential dependency unavailable.", nil)
		return
	}
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, r, http.StatusUnauthorized, "unauthenticated", "Authentication required.", nil)
		return
	}
	var profile profileResponse
	err := database.WithActor(r.Context(), s.pool, principal.UserID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `INSERT INTO public.profiles(id,display_name) VALUES($1,'') ON CONFLICT(id) DO NOTHING`, principal.UserID); err != nil {
			return err
		}
		return tx.QueryRow(r.Context(), `SELECT id::text,display_name FROM public.profiles WHERE id=$1`, principal.UserID).Scan(&profile.ID, &profile.DisplayName)
	})
	if err != nil {
		s.logger.Error("profile retrieval failed", "request_id", requestID(r.Context()))
		writeError(w, r, http.StatusInternalServerError, "internal_error", "The request could not be completed.", nil)
		return
	}
	writeJSON(w, http.StatusOK, profile)
}

func (s *Server) middleware(next http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(s.cfg.CORSOrigins))
	for _, origin := range s.cfg.CORSOrigins {
		allowed[origin] = struct{}{}
	}
	var budget requestBudget
	requests := make(chan struct{}, 16)
	uploads := make(chan struct{}, 2)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		rid := newRequestID()
		ctx := context.WithValue(r.Context(), requestIDKey{}, rid)
		w.Header().Set("X-Request-ID", rid)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Vary", "Origin")
		w.Header().Set("Cache-Control", "no-store")
		if origin := r.Header.Get("Origin"); origin != "" {
			if _, ok := allowed[origin]; !ok {
				writeError(w, r.WithContext(ctx), http.StatusForbidden, "cors_denied", "Origin is not allowed.", nil)
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Idempotency-Key, X-Request-ID")
			w.Header().Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		bodyLimit := s.cfg.BodyLimitBytes
		if strings.HasPrefix(r.URL.Path, "/api/v1/obligations/") && strings.HasSuffix(r.URL.Path, "/evidence") && strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/form-data") {
			bodyLimit = storage.MaxUploadBytes + 1<<20
		}
		if s.cfg.PrivateAIEnabled && r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/v1/agreements/") && strings.HasSuffix(r.URL.Path, "/documents") {
			bodyLimit = storage.MaxUploadBytes + 1<<16
		}
		if s.cfg.Environment == "production" && strings.HasPrefix(r.URL.Path, "/api/") {
			throttle := func() {
				w.Header().Set("Retry-After", "1")
				writeError(w, r.WithContext(ctx), http.StatusTooManyRequests, "rate_limited", "The service is busy. Retry shortly.", nil)
			}
			if !budget.take(started) {
				throttle()
				return
			}
			select {
			case requests <- struct{}{}:
				defer func() { <-requests }()
			default:
				throttle()
				return
			}
			if bodyLimit > s.cfg.BodyLimitBytes {
				select {
				case uploads <- struct{}{}:
					defer func() { <-uploads }()
				default:
					throttle()
					return
				}
			}
		}
		r.Body = http.MaxBytesReader(w, r.Body, bodyLimit)
		timeout := time.Duration(s.cfg.RequestTimeoutSec) * time.Second
		requestCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		handled := r.WithContext(requestCtx)
		tracked := &trackedWriter{ResponseWriter: w}
		defer func() {
			if recovered := recover(); recovered != nil {
				s.logger.Error("request panic recovered", "request_id", rid)
				if !tracked.written {
					writeError(tracked, r.WithContext(ctx), http.StatusInternalServerError, "internal_error", "The request could not be completed.", nil)
				}
			}
			s.logger.Info("http request", "request_id", rid, "route", handled.Pattern, "status", tracked.status, "duration_ms", time.Since(started).Milliseconds())
		}()
		next.ServeHTTP(tracked, handled)
	})
}

type trackedWriter struct {
	http.ResponseWriter
	written bool
	status  int
}

func (w *trackedWriter) WriteHeader(code int) {
	if !w.written {
		w.written = true
		w.status = code
		w.ResponseWriter.WriteHeader(code)
	}
}
func (w *trackedWriter) Write(b []byte) (int, error) {
	if !w.written {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return hex.EncodeToString([]byte(time.Now().UTC().Format("20060102150405.000000000")))
	}
	return hex.EncodeToString(b[:])
}
func requestID(ctx context.Context) string { v, _ := ctx.Value(requestIDKey{}).(string); return v }
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string, fields map[string]string) {
	writeJSON(w, status, errorEnvelope{Code: code, Message: message, RequestID: requestID(r.Context()), FieldErrors: fields})
}
