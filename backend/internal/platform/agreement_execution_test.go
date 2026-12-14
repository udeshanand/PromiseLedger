package platform

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/promiseledger/promiseledger/backend/internal/config"
)

func TestObligationRiskUsesUTCDeadlineAndLifecycle(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	before := now.Add(-time.Nanosecond)
	equal := now
	after := now.Add(time.Nanosecond)
	for _, tc := range []struct {
		state string
		due   *time.Time
		want  string
	}{
		{"PENDING", &before, "OVERDUE"},
		{"PENDING", &equal, "ON_TRACK"},
		{"PENDING", &after, "ON_TRACK"},
		{"ACCEPTED", &before, "COMPLETE"},
		{"SUPERSEDED", &before, "SUPERSEDED"},
		{"PENDING", nil, "ON_TRACK"},
	} {
		if got := obligationRisk(tc.state, tc.due, now); got != tc.want {
			t.Errorf("state=%s due=%v: got %s, want %s", tc.state, tc.due, got, tc.want)
		}
	}
}

func TestPhase3RoutesRequireAuthentication(t *testing.T) {
	s := NewServer(config.Config{RequestTimeoutSec: 1, BodyLimitBytes: 4096}, nil, nil)
	requests := []struct{ method, path string }{
		{"GET", "/api/v1/agreements/123e4567-e89b-12d3-a456-426614174000/obligations"},
		{"POST", "/api/v1/obligations/123e4567-e89b-12d3-a456-426614174000/submissions"},
		{"POST", "/api/v1/submissions/123e4567-e89b-12d3-a456-426614174000/review"},
		{"POST", "/api/v1/obligations/123e4567-e89b-12d3-a456-426614174000/evidence"},
		{"GET", "/api/v1/evidence/123e4567-e89b-12d3-a456-426614174000/download"},
		{"POST", "/api/v1/obligations/123e4567-e89b-12d3-a456-426614174000/payments"},
		{"POST", "/api/v1/payments/123e4567-e89b-12d3-a456-426614174000/confirm"},
		{"POST", "/api/v1/payments/123e4567-e89b-12d3-a456-426614174000/corrections"},
		{"POST", "/api/v1/payments/123e4567-e89b-12d3-a456-426614174000/correction-approvals"},
		{"POST", "/api/v1/agreements/123e4567-e89b-12d3-a456-426614174000/amendments"},
		{"POST", "/api/v1/amendments/123e4567-e89b-12d3-a456-426614174000/approve"},
		{"POST", "/api/v1/amendments/123e4567-e89b-12d3-a456-426614174000/withdraw"},
		{"POST", "/api/v1/agreements/123e4567-e89b-12d3-a456-426614174000/close"},
		{"GET", "/api/v1/agreements/123e4567-e89b-12d3-a456-426614174000/activity"},
		{"GET", "/api/v1/agreements/123e4567-e89b-12d3-a456-426614174000/report"},
	}
	for _, tc := range requests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			s.Handler().ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != 401 {
				t.Fatalf("got HTTP %d, want 401", w.Code)
			}
		})
	}
}
