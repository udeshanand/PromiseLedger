package platform

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/promiseledger/promiseledger/backend/internal/ai"
	"github.com/promiseledger/promiseledger/backend/internal/config"
)

const aiBodyLimit = 16 << 10

func localAI(cfg config.Config) *ai.Service {
	if cfg.Environment != "development" || cfg.Mode != "local" || !cfg.OllamaEnabled {
		return nil
	}
	provider, err := ai.NewOllama(cfg.OllamaBaseURL, cfg.OllamaModel)
	if err != nil {
		return nil
	}
	return ai.NewService(provider, cfg.OllamaModel)
}

func (s *Server) registerAIRoutes(mux *http.ServeMux) {
	if !s.cfg.PrivateAIEnabled && (s.cfg.Environment != "development" || s.cfg.Mode != "local") {
		return
	}
	for _, route := range []struct {
		pattern string
		fn      http.HandlerFunc
	}{
		{"GET /api/v1/agreements/{id}/ai", s.aiStatus},
		{"POST /api/v1/agreements/{id}/ai/preview", s.aiPreview},
		{"POST /api/v1/agreements/{id}/ai/runs", s.aiRun},
	} {
		mux.Handle(route.pattern, s.verifier.Middleware(route.fn))
	}
}

func (s *Server) requireAIMember(w http.ResponseWriter, r *http.Request) (string, bool) {
	w.Header().Set("Cache-Control", "no-store")
	principal, err := s.actor(r)
	if err == nil {
		id := r.PathValue("id")
		if !validID(id) {
			err = inaccessible()
		} else {
			err = s.transact(r, principal.UserID, func(tx pgx.Tx) error {
				_, err := member(r.Context(), tx, id, principal.UserID)
				return err
			})
		}
	}
	if err != nil {
		var failure apiFailure
		if errors.As(err, &failure) {
			writeError(w, r, failure.status, failure.code, failure.message, nil)
		} else {
			writeError(w, r, http.StatusServiceUnavailable, "not_ready", "Agreement access could not be verified.", nil)
		}
		return "", false
	}
	return principal.UserID, true
}

func (s *Server) aiStatus(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAIMember(w, r); ok {
		if s.cfg.PrivateAIEnabled {
			models := map[string]string{}
			if s.cloud != nil {
				models["gemini"], models["openai"] = ai.GeminiModel, ai.OpenAIModel
			}
			writeJSON(w, http.StatusOK, map[string]any{"enabled": s.ai != nil, "private_workspace": true, "cloud_models": models})
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"enabled": s.ai != nil})
	}
}

type aiRequest struct {
	Text      string `json:"text"`
	PreviewID string `json:"preview_id,omitempty"`
	Confirm   bool   `json:"confirm,omitempty"`
	APIKey    string `json:"api_key,omitempty"`
	privateSourceInput
	aiSelection
}

func parseAIRequest(w http.ResponseWriter, r *http.Request, target any) bool {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, aiBodyLimit))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeError(w, r, http.StatusRequestEntityTooLarge, "source_too_large", "The request exceeds the TXT extraction limit.", nil)
		return false
	}
	if err != nil || ai.DecodeJSON(data, target) != nil {
		writeError(w, r, http.StatusUnprocessableEntity, "invalid_input", "The extraction request is invalid.", nil)
		return false
	}
	return true
}

func (s *Server) aiPreview(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.requireAIMember(w, r)
	if !ok {
		return
	}
	var input struct {
		Text string `json:"text"`
		privateSourceInput
		aiSelection
	}
	if !parseAIRequest(w, r, &input) {
		return
	}
	if input.privateSourceInput != (privateSourceInput{}) {
		s.previewPrivateSource(w, r, actor, input.Text, input.privateSourceInput, input.aiSelection)
		return
	}
	if input.aiSelection != (aiSelection{}) {
		s.failPrivate(w, r, invalid("Cloud AI requires a private workspace source."))
		return
	}
	if s.ai == nil {
		writeAIFailure(w, r, ai.Unavailable)
		return
	}
	preview, err := s.ai.Preview(actor, r.PathValue("id"), input.Text)
	if err != nil {
		writeAIFailure(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, preview)
}

func (s *Server) aiRun(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.requireAIMember(w, r)
	if !ok {
		return
	}
	var input aiRequest
	if !parseAIRequest(w, r, &input) {
		return
	}
	if !input.Confirm || len(input.PreviewID) != 32 {
		writeError(w, r, http.StatusUnprocessableEntity, "confirmation_required", "Preview the text and confirm extraction.", nil)
		return
	}
	if input.privateSourceInput != (privateSourceInput{}) {
		s.runPrivateSource(w, r, actor, input)
		return
	}
	if input.aiSelection != (aiSelection{}) || input.APIKey != "" {
		s.failPrivate(w, r, invalid("Cloud AI requires a private workspace source."))
		return
	}
	if s.ai == nil {
		writeAIFailure(w, r, ai.Unavailable)
		return
	}
	actor, ok = s.requireAIMember(w, r)
	if !ok {
		return
	}
	// Keep the existing route deadline and leave time for the post-inference authorization check.
	ctx, cancel := inferenceContext(r.Context())
	defer cancel()
	result, err := s.ai.Run(ctx, actor, r.PathValue("id"), input.PreviewID, input.Text)
	if err != nil {
		writeAIFailure(w, r, err)
		return
	}
	if _, ok := s.requireAIMember(w, r); ok {
		writeJSON(w, http.StatusOK, result)
	}
}

func inferenceContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if deadline, exists := ctx.Deadline(); exists {
		return context.WithDeadline(ctx, deadline.Add(-500*time.Millisecond))
	}
	return context.WithCancel(ctx)
}

func writeAIFailure(w http.ResponseWriter, r *http.Request, err error) {
	switch err {
	case ai.InvalidSource:
		writeError(w, r, 422, string(ai.InvalidSource), "Enter a nonempty synthetic TXT excerpt of at most 2,400 UTF-8 bytes.", nil)
	case ai.StalePreview:
		writeError(w, r, 409, string(ai.StalePreview), "Review the current source and permissions, then create a new preview.", nil)
	case ai.Busy:
		writeError(w, r, 429, string(ai.Busy), "AI processing is busy. Try again or continue editing manually.", nil)
	case ai.Timeout:
		writeError(w, r, 503, string(ai.Timeout), "AI processing timed out. Check your private history or continue editing manually.", nil)
	case ai.Refused:
		writeError(w, r, 503, string(ai.Refused), "The model declined to process this source. Review the source or continue editing manually.", nil)
	case ai.InvalidOutput:
		writeError(w, r, 503, string(ai.InvalidOutput), "The model response could not be verified. Continue editing manually.", nil)
	case ai.InvalidKey:
		writeError(w, r, 422, string(ai.InvalidKey), "Enter a valid API key for the selected provider and check its permissions.", nil)
	case ai.UnsupportedModel:
		writeError(w, r, 422, string(ai.UnsupportedModel), "Select a supported model and confirm that your provider project has access.", nil)
	case ai.RateLimited:
		writeError(w, r, 429, string(ai.RateLimited), "A request or provider quota limit was reached. Wait and check your provider quota.", nil)
	case ai.Cancelled:
		writeError(w, r, 408, string(ai.Cancelled), "AI processing was cancelled. Check your private history before starting another request.", nil)
	default:
		writeError(w, r, 503, string(ai.Unavailable), "AI processing is unavailable. Check your selected mode or continue editing manually.", nil)
	}
}
