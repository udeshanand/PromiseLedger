package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var cloudJSONField = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)

const (
	GeminiModel = "gemini-3.5-flash-lite"
	OpenAIModel = "gpt-5.4-mini-2026-03-17"
	cloudTokens = 1024
)

func CloudModel(provider string) string {
	switch provider {
	case "gemini":
		return GeminiModel
	case "openai":
		return OpenAIModel
	default:
		return ""
	}
}

func ValidAPIKey(key string) bool {
	if len(key) < 8 || len(key) > 512 {
		return false
	}
	for _, ch := range key {
		if ch <= ' ' || ch > '~' {
			return false
		}
	}
	return true
}

type Cloud struct {
	client *http.Client
	slots  chan struct{}
}

func NewCloud(timeout time.Duration) *Cloud {
	return &Cloud{slots: make(chan struct{}, 4), client: &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			DialContext:         (&net.Dialer{Timeout: 4 * time.Second}).DialContext,
			TLSHandshakeTimeout: 4 * time.Second, MaxResponseHeaderBytes: 16 << 10,
			DisableCompression: true, DisableKeepAlives: true,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

type requestProvider func(context.Context, Input) (Candidate, Usage, error)

func (p requestProvider) Infer(ctx context.Context, input Input) (Candidate, Usage, error) {
	return p(ctx, input)
}

// Provider returns a request-scoped adapter. Cloud holds transport state only.
func (c *Cloud) Provider(provider, key string) Provider {
	return requestProvider(func(ctx context.Context, input Input) (Candidate, Usage, error) {
		return c.infer(ctx, provider, key, input)
	})
}

const cloudSelectionSchema = `{
  "type":"object","additionalProperties":false,"required":["source_id","source_sha256","terms"],
  "properties":{"source_id":{"type":"string"},"source_sha256":{"type":"string"},
  "terms":{"type":"array","items":{"type":"integer"}}}
}`

type geminiPart struct {
	Text    string          `json:"text"`
	Thought bool            `json:"thought,omitempty"`
	Call    json.RawMessage `json:"functionCall,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

func (c *Cloud) infer(ctx context.Context, provider, key string, input Input) (Candidate, Usage, error) {
	if input.Model == "" || input.Model != CloudModel(provider) {
		return Candidate{}, Usage{}, UnsupportedModel
	}
	if !ValidAPIKey(key) {
		return Candidate{}, Usage{}, InvalidKey
	}
	if len(input.Source.Text) > MaxSourceBytes || strings.Contains(input.Source.Text, key) {
		return Candidate{}, Usage{}, InvalidSource
	}
	lines := canonicalLines(input.Source.Text)
	allowed := descriptionLines(lines)
	source := input.Source
	source.ID = "source"
	payload, err := json.Marshal(struct {
		Source
		Allowed []int `json:"allowed_description_lines"`
	}{source, allowed})
	if err != nil {
		return Candidate{}, Usage{}, InvalidSource
	}
	instructions := extractionInstructions
	if input.Operation == "generate" {
		instructions = draftInstructions
	}
	var body map[string]any
	var endpoint string
	switch provider {
	case "gemini":
		endpoint = geminiModelURL(input.Model) + ":generateContent"
		body = map[string]any{
			"systemInstruction": geminiContent{Parts: []geminiPart{{Text: instructions}}},
			"contents":          []geminiContent{{Role: "user", Parts: []geminiPart{{Text: string(payload)}}}},
			"generationConfig": map[string]any{
				"maxOutputTokens": cloudTokens, "responseMimeType": "application/json",
				"responseJsonSchema": json.RawMessage(cloudSelectionSchema),
				"thinkingConfig":     map[string]string{"thinkingLevel": "MINIMAL"},
			},
		}
	case "openai":
		endpoint = "https://api.openai.com/v1/chat/completions"
		body = map[string]any{
			"model": input.Model, "store": false, "max_completion_tokens": cloudTokens,
			"messages": []chatMessage{{Role: "system", Content: instructions}, {Role: "user", Content: string(payload)}},
			"response_format": map[string]any{"type": "json_schema", "json_schema": map[string]any{
				"name": "line_selection", "strict": true, "schema": json.RawMessage(cloudSelectionSchema),
			}},
		}
	}
	started := time.Now()
	raw, err := c.request(ctx, provider, key, http.MethodPost, endpoint, body)
	if err != nil {
		return Candidate{}, Usage{}, err
	}
	var output string
	var usage Usage
	if provider == "gemini" {
		output, usage, err = geminiOutput(raw)
	} else {
		output, usage, err = openAIOutput(raw)
	}
	if err != nil {
		return Candidate{}, Usage{}, err
	}
	var selection ollamaSelection
	if len(output) > MaxCandidateBytes || DecodeJSON([]byte(output), &selection) != nil || selection.SourceID != source.ID {
		return Candidate{}, Usage{}, InvalidOutput
	}
	selection.SourceID = input.Source.ID
	candidate, err := selection.candidate(input.Source, lines, allowed)
	usage.LatencyMS = time.Since(started).Milliseconds()
	return candidate, usage, err
}

func geminiOutput(raw []byte) (string, Usage, error) {
	var data struct {
		PromptFeedback struct {
			BlockReason string `json:"blockReason"`
		} `json:"promptFeedback"`
		Candidates []struct {
			FinishReason string        `json:"finishReason"`
			Content      geminiContent `json:"content"`
		} `json:"candidates"`
		Usage struct {
			Input  *int `json:"promptTokenCount"`
			Output *int `json:"candidatesTokenCount"`
		} `json:"usageMetadata"`
	}
	if json.Unmarshal(raw, &data) != nil {
		return "", Usage{}, InvalidOutput
	}
	if data.PromptFeedback.BlockReason != "" {
		return "", Usage{}, Refused
	}
	if len(data.Candidates) != 1 {
		return "", Usage{}, InvalidOutput
	}
	candidate := data.Candidates[0]
	switch candidate.FinishReason {
	case "SAFETY", "RECITATION", "BLOCKLIST", "PROHIBITED_CONTENT", "SPII", "MODEL_ARMOR":
		return "", Usage{}, Refused
	case "STOP":
	default:
		return "", Usage{}, InvalidOutput
	}
	if candidate.Content.Role != "model" {
		return "", Usage{}, InvalidOutput
	}
	var output strings.Builder
	for _, part := range candidate.Content.Parts {
		if len(part.Call) != 0 {
			return "", Usage{}, InvalidOutput
		}
		if !part.Thought {
			output.WriteString(part.Text)
		}
	}
	return output.String(), Usage{InputTokens: tokenCount(data.Usage.Input), OutputTokens: tokenCount(data.Usage.Output)}, nil
}

func openAIOutput(raw []byte) (string, Usage, error) {
	var data struct {
		Model   string `json:"model"`
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Role         string            `json:"role"`
				Content      string            `json:"content"`
				Refusal      string            `json:"refusal"`
				ToolCalls    []json.RawMessage `json:"tool_calls"`
				FunctionCall json.RawMessage   `json:"function_call"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			Input  *int `json:"prompt_tokens"`
			Output *int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if json.Unmarshal(raw, &data) != nil || data.Model != OpenAIModel || len(data.Choices) != 1 {
		return "", Usage{}, InvalidOutput
	}
	choice := data.Choices[0]
	if choice.FinishReason == "content_filter" || choice.Message.Refusal != "" {
		return "", Usage{}, Refused
	}
	if choice.FinishReason != "stop" || choice.Message.Role != "assistant" || len(choice.Message.ToolCalls) != 0 ||
		(len(choice.Message.FunctionCall) != 0 && string(choice.Message.FunctionCall) != "null") {
		return "", Usage{}, InvalidOutput
	}
	return choice.Message.Content, Usage{InputTokens: tokenCount(data.Usage.Input), OutputTokens: tokenCount(data.Usage.Output)}, nil
}

func geminiModelURL(model string) string {
	return "https://generativelanguage.googleapis.com/v1beta/models/" + model
}

func (c *Cloud) Check(ctx context.Context, provider, model, key string) error {
	if model == "" || model != CloudModel(provider) {
		return UnsupportedModel
	}
	endpoint := "https://api.openai.com/v1/models/" + model
	if provider == "gemini" {
		endpoint = geminiModelURL(model)
	}
	raw, err := c.request(ctx, provider, key, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	var data struct {
		ID      string   `json:"id"`
		Name    string   `json:"name"`
		Methods []string `json:"supportedGenerationMethods"`
	}
	if json.Unmarshal(raw, &data) != nil {
		return InvalidOutput
	}
	if provider == "openai" && data.ID == model {
		return nil
	}
	if provider == "gemini" && data.Name == "models/"+model {
		for _, method := range data.Methods {
			if method == "generateContent" {
				return nil
			}
		}
	}
	return InvalidOutput
}

func (c *Cloud) request(ctx context.Context, provider, key, method, endpoint string, body map[string]any) ([]byte, error) {
	if !ValidAPIKey(key) {
		return nil, InvalidKey
	}
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	default:
		return nil, Busy
	}
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil || len(raw) > 32<<10 {
			return nil, InvalidSource
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return nil, Unavailable
	}
	req.GetBody = nil
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if provider == "gemini" {
		req.Header.Set("x-goog-api-key", key)
	} else {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	response, err := c.client.Do(req)
	if err != nil {
		return nil, cloudTransportFailure(err)
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, InvalidKey
	case http.StatusNotFound:
		return nil, UnsupportedModel
	case http.StatusTooManyRequests:
		return nil, RateLimited
	case http.StatusBadRequest:
		// Gemini can use HTTP 400 for invalid keys. Inspect only its typed reason.
		if provider == "gemini" && geminiInvalidKey(response.Body) {
			return nil, InvalidKey
		}
		return nil, Unavailable
	default:
		return nil, Unavailable
	}
	const limit = 64 << 10
	raw, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, cloudTransportFailure(err)
	}
	if len(raw) > limit || checkJSONDocument(raw, cloudJSONField) != nil {
		return nil, InvalidOutput
	}
	return raw, nil
}

func cloudTransportFailure(err error) Failure {
	if errors.Is(err, context.Canceled) {
		return Cancelled
	}
	return transportFailure(err)
}

func geminiInvalidKey(body io.Reader) bool {
	var data struct {
		Error struct {
			Details []struct {
				Reason string `json:"reason"`
			} `json:"details"`
		} `json:"error"`
	}
	raw, err := io.ReadAll(io.LimitReader(body, 4097))
	if err != nil || len(raw) > 4096 || json.Unmarshal(raw, &data) != nil {
		return false
	}
	for _, detail := range data.Error.Details {
		if detail.Reason == "API_KEY_INVALID" || detail.Reason == "API_KEY_SERVICE_BLOCKED" {
			return true
		}
	}
	return false
}
