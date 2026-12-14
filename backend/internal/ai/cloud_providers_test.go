package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type fixtureTransport func(*http.Request) (*http.Response, error)

func (f fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCloudProviderContracts(t *testing.T) {
	const credential = "fixture-key-distinct"
	for _, provider := range []string{"gemini", "openai"} {
		t.Run(provider, func(t *testing.T) {
			for _, tc := range []struct {
				name string
				want error
			}{
				{"extract", nil}, {"generate", nil}, {"check", nil}, {"invalid key", InvalidKey},
				{"rate limited", RateLimited}, {"timeout", Timeout}, {"cancelled", Cancelled},
				{"malformed", InvalidOutput}, {"oversized", InvalidOutput}, {"refusal", Refused},
				{"unsupported", UnsupportedModel}, {"redirect", Unavailable}, {"provider unavailable", Unavailable}, {"secret in source", InvalidSource},
			} {
				t.Run(tc.name, func(t *testing.T) {
					model := CloudModel(provider)
					source := Source{ID: "internal-document-id", Text: sampleText, SHA256: sourceDigest(sampleText)}
					var requests atomic.Int32
					received := make(chan struct{}, 1)
					server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						requests.Add(1)
						body, _ := io.ReadAll(r.Body)
						if strings.Contains(string(body), credential) || strings.Contains(string(body), source.ID) || r.URL.RawQuery != "" {
							t.Error("request exposed credential or private identifiers")
						}
						if provider == "gemini" && (r.Header.Get("x-goog-api-key") != credential || r.Header.Get("Authorization") != "") ||
							provider == "openai" && (r.Header.Get("Authorization") != "Bearer "+credential || r.Header.Get("x-goog-api-key") != "") {
							t.Error("provider authentication contract mismatch")
						}
						switch tc.name {
						case "check":
							if r.Method != "GET" || len(body) != 0 {
								t.Error("connection check submitted inference content")
							}
							fmt.Fprintf(w, `{"id":%q,"name":%q,"supportedGenerationMethods":["generateContent"]}`, model, "models/"+model)
							return
						case "timeout", "cancelled":
							received <- struct{}{}
							select {
							case <-r.Context().Done():
							case <-time.After(time.Second):
							}
							return
						case "invalid key":
							if provider == "gemini" {
								w.WriteHeader(400)
								fmt.Fprintf(w, `{"error":{"message":%q,"details":[{"reason":"API_KEY_INVALID"}]}}`, credential)
							} else {
								http.Error(w, credential, 401)
							}
							return
						case "rate limited":
							http.Error(w, credential, 429)
							return
						case "provider unavailable":
							http.Error(w, credential, 503)
							return
						case "malformed":
							fmt.Fprint(w, `{"broken":`)
							return
						case "oversized":
							fmt.Fprint(w, strings.Repeat("x", 65<<10))
							return
						case "redirect":
							http.Redirect(w, r, "/unexpected-redirect", 307)
							return
						}
						if tc.name == "extract" || tc.name == "generate" {
							var payload struct {
								Model       string          `json:"model"`
								Messages    []chatMessage   `json:"messages"`
								Contents    []geminiContent `json:"contents"`
								Instruction geminiContent   `json:"systemInstruction"`
								MaxTokens   int             `json:"max_completion_tokens"`
								Store       *bool           `json:"store"`
								Format      json.RawMessage `json:"response_format"`
								Config      struct {
									MaxTokens int             `json:"maxOutputTokens"`
									MIME      string          `json:"responseMimeType"`
									Schema    json.RawMessage `json:"responseJsonSchema"`
								} `json:"generationConfig"`
							}
							if json.Unmarshal(body, &payload) != nil {
								t.Error("malformed request body")
								return
							}
							var instructions, document string
							if provider == "gemini" {
								if len(payload.Contents) != 1 || len(payload.Contents[0].Parts) != 1 || len(payload.Instruction.Parts) != 1 ||
									payload.Config.MaxTokens != cloudTokens || payload.Config.MIME != "application/json" || len(payload.Config.Schema) == 0 {
									t.Error("Gemini request contract mismatch")
									return
								}
								instructions, document = payload.Instruction.Parts[0].Text, payload.Contents[0].Parts[0].Text
							} else {
								if len(payload.Messages) != 2 || payload.Model != model || payload.MaxTokens != cloudTokens ||
									payload.Store == nil || *payload.Store || !strings.Contains(string(payload.Format), `"strict":true`) {
									t.Error("OpenAI request contract mismatch")
									return
								}
								instructions, document = payload.Messages[0].Content, payload.Messages[1].Content
							}
							want := extractionInstructions
							if tc.name == "generate" {
								want = draftInstructions
							}
							var got Source
							if instructions != want || json.Unmarshal([]byte(document), &got) != nil ||
								got != (Source{ID: "source", Text: source.Text, SHA256: source.SHA256}) {
								t.Error("provider did not receive the exact approved source")
							}
						}
						content := fmt.Sprintf(`{"source_id":"source","source_sha256":%q,"terms":[1]}`, source.SHA256)
						if provider == "gemini" {
							if tc.name == "refusal" {
								fmt.Fprint(w, `{"promptFeedback":{"blockReason":"SAFETY"}}`)
								return
							}
							fmt.Fprintf(w, `{"candidates":[{"finishReason":"STOP","content":{"role":"model","parts":[{"text":%q}]}}],"usageMetadata":{"promptTokenCount":11,"candidatesTokenCount":4}}`, content)
						} else if tc.name == "refusal" {
							fmt.Fprintf(w, `{"model":%q,"choices":[{"finish_reason":"stop","message":{"role":"assistant","refusal":%q}}]}`, model, credential)
						} else {
							fmt.Fprintf(w, `{"model":%q,"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":%q}}],"usage":{"prompt_tokens":11,"completion_tokens":4}}`, model, content)
						}
					}))
					defer server.Close()
					c := NewCloud(time.Second)
					if tc.name == "timeout" {
						c.client.Timeout = 75 * time.Millisecond
					}
					transport := c.client.Transport
					c.client.Transport = fixtureTransport(func(request *http.Request) (*http.Response, error) {
						expected := "https://api.openai.com/v1/chat/completions"
						if tc.name == "check" {
							expected = "https://api.openai.com/v1/models/" + model
						}
						if provider == "gemini" {
							expected = geminiModelURL(model)
							if tc.name != "check" {
								expected += ":generateContent"
							}
						}
						if request.URL.String() != expected || request.GetBody != nil || request.Header.Get("Idempotency-Key") != "" {
							t.Error("provider request was redirectable, replayable, or used the wrong endpoint")
						}
						loopback, _ := http.NewRequest(request.Method, server.URL+request.URL.Path, request.Body)
						loopback = loopback.WithContext(request.Context())
						loopback.Header = request.Header
						return transport.RoundTrip(loopback)
					})
					ctx, cancel := context.WithCancel(context.Background())
					defer cancel()
					if tc.name == "check" {
						if err := c.Check(ctx, provider, model, credential); err != nil {
							t.Fatal(err)
						}
						return
					}
					if tc.name == "cancelled" {
						go func() {
							select {
							case <-received:
								cancel()
							case <-ctx.Done():
							}
						}()
					}
					wantCalls := int32(1)
					input := Input{Source: source, Model: model, Operation: "extract"}
					switch tc.name {
					case "generate":
						input.Operation = "generate"
					case "unsupported":
						input.Model, wantCalls = "unauthorized-model", 0
					case "secret in source":
						input.Source.Text, wantCalls = credential, 0
					}
					candidate, usage, err := c.Provider(provider, credential).Infer(ctx, input)
					if err != tc.want || requests.Load() != wantCalls {
						t.Fatalf("result=%v want=%v attempts=%d want=%d", err, tc.want, requests.Load(), wantCalls)
					}
					if err == nil {
						result, err := Validate(input, candidate)
						if err != nil || len(result.Terms) != 1 || len(result.Terms[0].Citations) != 4 ||
							usage.InputTokens == nil || *usage.InputTokens != 11 {
							t.Fatalf("response failed grounding or usage validation: %v", err)
						}
					}
				})
			}
		})
	}
}
