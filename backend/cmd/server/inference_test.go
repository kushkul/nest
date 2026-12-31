package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"nest-backend/internal/summary"
)

type inferenceTransport func(*http.Request) (*http.Response, error)

func (f inferenceTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestSummarizationProviderConfiguration(t *testing.T) {
	const post = "Cache invalidation\nMeasure hit rates before tuning eviction."
	excerpt := summary.Preview{Title: "Cache invalidation", Summary: "Measure hit rates before tuning eviction."}
	generated := summary.Preview{Title: "Measure cache hit rates first", Summary: "Track hits before tuning the eviction policy."}

	for _, tt := range []struct {
		name          string
		features      featureFlags
		openAIStatus  int
		openRouterKey string
		routerStatus  int
		groqStatus    int
		openAIModel   string
		wantModel     string
		wantReasoning string
		wantPreview   summary.Preview
		wantHosts     []string
	}{
		{name: "external summarization disabled", wantPreview: excerpt},
		{
			name: "OpenAI defaults to Luna", features: featureFlags{ExternalPostSummarization: true},
			openAIStatus: 200, wantModel: "gpt-6-luna", wantReasoning: "none",
			wantPreview: generated, wantHosts: []string{"api.openai.com"},
		},
		{
			name: "configured OpenAI model", features: featureFlags{ExternalPostSummarization: true},
			openAIStatus: 200, openAIModel: " gpt-5.4-mini ", wantModel: "gpt-5.4-mini",
			wantPreview: generated, wantHosts: []string{"api.openai.com"},
		},
		{
			name: "OpenRouter succeeds before Groq and OpenAI", features: featureFlags{ExternalPostSummarization: true},
			openRouterKey: "router-key", routerStatus: 200, groqStatus: 200,
			wantPreview: generated, wantHosts: []string{"openrouter.ai"},
		},
		{
			name: "Groq succeeds after OpenRouter fails", features: featureFlags{ExternalPostSummarization: true},
			openRouterKey: "router-key", routerStatus: 429, groqStatus: 200,
			wantPreview: generated, wantHosts: []string{"openrouter.ai", "api.groq.com"},
		},
		{
			name: "OpenAI is the last fallback", features: featureFlags{ExternalPostSummarization: true},
			openAIStatus: 200, openRouterKey: "router-key", routerStatus: 503, groqStatus: 503,
			wantModel: "gpt-6-luna", wantReasoning: "none",
			wantPreview: generated, wantHosts: []string{"openrouter.ai", "api.groq.com", "api.openai.com"},
		},
		{name: "OpenAI key does not enable tagging", features: featureFlags{ExternalPostTagging: true}, wantPreview: excerpt},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("OPENAI_API_KEY", " openai-fixture-key ")
			t.Setenv("OPENAI_SUMMARY_MODEL", tt.openAIModel)
			t.Setenv("OPENROUTER_API_KEY", tt.openRouterKey)
			groqKey := ""
			if tt.groqStatus != 0 {
				groqKey = "groq-fixture-key"
			}
			t.Setenv("GROQ_API_KEY", groqKey)
			var hosts []string
			originalTransport := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = originalTransport })
			http.DefaultTransport = inferenceTransport(func(req *http.Request) (*http.Response, error) {
				defer req.Body.Close()
				host := req.URL.Hostname()
				hosts = append(hosts, host)
				var status int
				switch host {
				case "openrouter.ai":
					status = tt.routerStatus
				case "api.groq.com":
					status = tt.groqStatus
				case "api.openai.com":
					if req.Method != http.MethodPost || req.URL.String() != "https://api.openai.com/v1/chat/completions" || req.Header.Get("Authorization") != "Bearer openai-fixture-key" {
						t.Fatal("unexpected OpenAI endpoint or authentication")
					}
					var payload struct {
						Model           string
						Messages        []struct{ Role, Content string }
						Format          json.RawMessage `json:"response_format"`
						Provider        json.RawMessage
						ReasoningEffort string `json:"reasoning_effort"`
					}
					if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
						t.Fatal(err)
					}
					if payload.Model != tt.wantModel || payload.ReasoningEffort != tt.wantReasoning || len(payload.Messages) != 2 || payload.Messages[1].Content != "<post>\n"+post+"\n</post>" ||
						!strings.Contains(string(payload.Format), `"required":["title","summary"]`) || payload.Provider != nil {
						t.Fatalf("unexpected OpenAI payload: %+v", payload)
					}
					status = tt.openAIStatus
				}
				if status == 0 {
					t.Fatalf("unexpected request to %s", host)
				}
				const completion = `{"choices":[{"finish_reason":"stop","message":{"content":"{\"title\":\"Measure cache hit rates first\",\"summary\":\"Track hits before tuning the eviction policy.\"}"}}]}`
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(completion))}, nil
			})

			service, tagger := newInferenceServices(tt.features)
			if got := service.Summarize(context.Background(), post); got != tt.wantPreview {
				t.Fatalf("preview = %+v, want %+v", got, tt.wantPreview)
			}
			if !slices.Equal(hosts, tt.wantHosts) || tagger != nil {
				t.Fatalf("unexpected provider calls or tagging configuration: %v, auto-tagging=%v", hosts, tagger != nil)
			}
		})
	}
}
