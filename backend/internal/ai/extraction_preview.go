package ai

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

const (
	previewTTL  = 2 * time.Minute
	maxPreviews = 128
)

type Preview struct {
	ID        string    `json:"preview_id"`
	Source    Source    `json:"source"`
	Model     string    `json:"model"`
	ExpiresAt time.Time `json:"expires_at"`
	Provider  string    `json:"provider,omitempty"`
}

type Result struct {
	Extraction
	Model string `json:"model"`
	Usage Usage  `json:"usage"`
}

type previewRecord struct {
	actor, agreement, digest string
	expiresAt                time.Time
	binding                  SourceBinding
}

// SourceBinding distinguishes an imported page or requirements brief from a
// Phase 4A pasted excerpt and binds the exact canonical range to confirmation.
type SourceBinding struct {
	Operation      string
	DocumentID     string
	DocumentSHA256 string
	Page           int
	Start          int
	End            int
	Provider       string
	Model          string
	Consent        [2]string
	Preference     string
}

// Service keeps only short-lived preview metadata and one process-local inference slot.
type Service struct {
	provider  Provider
	model     string
	now       func() time.Time
	mu        sync.Mutex
	previews  map[string]previewRecord
	inference chan struct{}
}

func NewService(provider Provider, model string) *Service {
	return &Service{provider: provider, model: model, now: time.Now, previews: make(map[string]previewRecord), inference: make(chan struct{}, 1)}
}

func (s *Service) Preview(actor, agreement, text string) (Preview, error) {
	return s.PreviewBound(actor, agreement, text, SourceBinding{})
}

func (s *Service) PreviewBound(actor, agreement, text string, binding SourceBinding) (Preview, error) {
	normalized, err := NormalizeSource(text)
	if err != nil {
		return Preview{}, err
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return Preview{}, Unavailable
	}
	id, digest := hex.EncodeToString(nonce[:]), sourceDigest(normalized)
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for id, previous := range s.previews {
		if !previous.expiresAt.After(now) || (previous.actor == actor && previous.agreement == agreement) {
			delete(s.previews, id)
		}
	}
	if len(s.previews) >= maxPreviews {
		return Preview{}, Busy
	}
	expires := now.Add(previewTTL).UTC()
	s.previews[id] = previewRecord{actor: actor, agreement: agreement, digest: digest, expiresAt: expires, binding: binding}
	sourceID := id
	if binding.DocumentID != "" {
		sourceID = binding.DocumentID
	}
	model := s.model
	if binding.Model != "" {
		model = binding.Model
	}
	return Preview{ID: id, Source: Source{ID: sourceID, SHA256: digest, Text: normalized}, Model: model, ExpiresAt: expires, Provider: binding.Provider}, nil
}

func (s *Service) Run(ctx context.Context, actor, agreement, previewID, text string) (Result, error) {
	return s.RunBound(ctx, actor, agreement, previewID, text, SourceBinding{}, nil)
}

func (s *Service) RunBound(ctx context.Context, actor, agreement, previewID, text string, binding SourceBinding, reserve func(string, string) error) (Result, error) {
	return s.RunBoundWith(ctx, actor, agreement, previewID, text, binding, s.provider, reserve)
}

func (s *Service) RunBoundWith(ctx context.Context, actor, agreement, previewID, text string, binding SourceBinding, provider Provider, reserve func(string, string) error) (Result, error) {
	normalized, err := NormalizeSource(text)
	if err != nil {
		return Result{}, err
	}
	sourceID := previewID
	if binding.DocumentID != "" {
		sourceID = binding.DocumentID
	}
	model := s.model
	if binding.Model != "" {
		model = binding.Model
	}
	input := Input{Source: Source{ID: sourceID, SHA256: sourceDigest(normalized), Text: normalized}, Model: model, Operation: binding.Operation}
	if err := s.admit(ctx, actor, agreement, previewID, input.Source.SHA256, binding); err != nil {
		return Result{}, err
	}
	defer func() { <-s.inference }()
	if reserve != nil {
		if err := reserve(model, input.Source.SHA256); err != nil {
			return Result{}, err
		}
	}
	candidate, usage, err := provider.Infer(ctx, input)
	if err != nil {
		// Only the provider failure taxonomy crosses into the API error/logging path.
		switch err {
		case Timeout, Refused, InvalidOutput, Unavailable, InvalidSource, InvalidKey, UnsupportedModel, RateLimited, Cancelled, Busy:
			return Result{}, err
		default:
			return Result{}, Unavailable
		}
	}
	validated, err := Validate(input, candidate)
	if err != nil {
		return Result{}, err
	}
	if binding.DocumentID != "" {
		for i := range validated.Terms {
			for j := range validated.Terms[i].Citations {
				citation := &validated.Terms[i].Citations[j]
				start, end := *citation.Start+binding.Start, *citation.End+binding.Start
				citation.Start, citation.End = &start, &end
				citation.DocumentSHA256 = binding.DocumentSHA256
				if binding.Page > 0 {
					citation.Page = &binding.Page
				}
			}
		}
	}
	return Result{Extraction: validated, Model: model, Usage: usage}, nil
}

func (s *Service) admit(ctx context.Context, actor, agreement, previewID, digest string, binding SourceBinding) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	preview, exists := s.previews[previewID]
	if !exists || preview.actor != actor || preview.agreement != agreement || preview.digest != digest || preview.binding != binding || !preview.expiresAt.After(s.now()) {
		return StalePreview
	}
	if ctx.Err() != nil {
		return Timeout
	}
	select {
	case s.inference <- struct{}{}:
		delete(s.previews, previewID)
		return nil
	default:
		return Busy
	}
}
