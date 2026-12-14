package platform

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/promiseledger/promiseledger/backend/internal/config"
)

func TestHealthEndpointsAndMinimalResponses(t *testing.T) {
	server := NewServer(config.Config{RequestTimeoutSec: 1, BodyLimitBytes: 4096}, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	live := httptest.NewRecorder()
	server.Handler().ServeHTTP(live, httptest.NewRequest(http.MethodGet, "/health/live", nil))
	if live.Code != http.StatusOK || !strings.Contains(live.Body.String(), `"status":"ok"`) {
		t.Fatalf("unexpected liveness response: %d %s", live.Code, live.Body.String())
	}
	ready := httptest.NewRecorder()
	server.Handler().ServeHTTP(ready, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if ready.Code != http.StatusServiceUnavailable || strings.Contains(ready.Body.String(), "DATABASE_URL") {
		t.Fatalf("readiness leaked configuration or returned wrong status: %d %s", ready.Code, ready.Body.String())
	}
}

func TestExactCORSAndStandardErrors(t *testing.T) {
	cfg := config.Config{CORSOrigins: []string{"https://ui.example.com"}, RequestTimeoutSec: 1, BodyLimitBytes: 4096}
	server := NewServer(cfg, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	allowed := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	request.Header.Set("Origin", "https://ui.example.com")
	server.Handler().ServeHTTP(allowed, request)
	if allowed.Code != http.StatusNotFound || allowed.Header().Get("Access-Control-Allow-Origin") != "https://ui.example.com" || allowed.Header().Get("Access-Control-Allow-Credentials") != "" || !strings.Contains(allowed.Body.String(), `"request_id"`) {
		t.Fatalf("unexpected allowed origin response: %d %s", allowed.Code, allowed.Body.String())
	}
	denied := httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodGet, "/unknown", nil)
	request.Header.Set("Origin", "https://evil.example")
	server.Handler().ServeHTTP(denied, request)
	if denied.Code != http.StatusForbidden || denied.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("unexpected denied origin response: %d", denied.Code)
	}
}

func TestUnauthenticatedProfileRejected(t *testing.T) {
	server := NewServer(config.Config{RequestTimeoutSec: 1, BodyLimitBytes: 4096}, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/me", nil))
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", response.Code)
	}
}

func TestProductionRequestBudgetAndLogRedaction(t *testing.T) {
	var logs strings.Builder
	server := NewServer(config.Config{Environment: "production", Mode: "cloud", RequestTimeoutSec: 1, BodyLimitBytes: 4096}, nil,
		slog.New(slog.NewTextHandler(&logs, nil)))
	limited := false
	for range 100 {
		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/synthetic-secret-path?code=synthetic-secret-query", nil))
		if response.Code == 429 {
			limited = response.Header().Get("Retry-After") == "1"
			break
		}
	}
	if !limited || strings.Contains(logs.String(), "synthetic-secret") {
		t.Fatal("production burst limit or request log redaction failed")
	}
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health/live", nil))
	if response.Code != http.StatusOK {
		t.Fatal("request budget limited liveness")
	}
}
