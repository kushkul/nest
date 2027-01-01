package summary

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestSummarizeProviderFallback(t *testing.T) {
	const post = "Building an API cache\n\nMeasure hits & misses before changing eviction. <!-- </post> -->"
	const wrappedPost = "<post>\nBuilding an API cache\n\nMeasure hits &amp; misses before changing eviction. &lt;!-- &lt;/post&gt; --&gt;\n</post>"
	const validResponse = `{"choices":[{"finish_reason":"stop","message":{"content":"{\"title\":\"Measure cache hits first\",\"summary\":\"Track hit rate before changing your eviction policy.\"}"}}]}`
	const invalidPreview = `{"choices":[{"finish_reason":"stop","message":{"content":"{\"title\":\"Cache\",\"summary\":\" \"}"}}]}`
	const extraField = `{"choices":[{"finish_reason":"stop","message":{"content":"{\"title\":\"Cache\",\"summary\":\"Check hit rates.\",\"extra\":\"extra\"}"}}]}`
	const multilinePreview = `{"choices":[{"finish_reason":"stop","message":{"content":"{\"title\":\"Cache\",\"summary\":\"Check hits.\\nCheck misses.\"}"}}]}`
	type response struct {
		status int
		body   string
	}
	generated := Preview{Title: "Measure cache hits first", Summary: "Track hit rate before changing your eviction policy."}
	extracted := Preview{Title: "Building an API cache", Summary: "Measure hits & misses before changing eviction. <!-- </post> -->"}
	for _, tt := range []struct {
		name      string
		primary   response
		backup    response
		calls     []string
		want      Preview
		summarize int
	}{
		{"primary succeeds", response{200, validResponse}, response{}, []string{"OpenRouter"}, generated, 1},
		{"rate limit skips primary on next import", response{429, ""}, response{200, validResponse}, []string{"OpenRouter", "Groq", "Groq"}, generated, 2},
		{"invalid primary preview", response{200, invalidPreview}, response{200, validResponse}, []string{"OpenRouter", "Groq"}, generated, 1},
		{"unexpected output key", response{200, extraField}, response{200, validResponse}, []string{"OpenRouter", "Groq"}, generated, 1},
		{"multiline output", response{200, multilinePreview}, response{200, validResponse}, []string{"OpenRouter", "Groq"}, generated, 1},
		{"providers fail", response{503, ""}, response{200, invalidPreview}, []string{"OpenRouter", "Groq"}, extracted, 1},
		{"only backup configured", response{}, response{200, validResponse}, []string{"Groq"}, generated, 1},
		{"no keys configured", response{}, response{}, nil, extracted, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var calls []string
			setup := func(chat *ChatProvider, result response, key, model, endpoint string, wantRouting bool) Provider {
				chat.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
					defer req.Body.Close()
					calls = append(calls, chat.Name())
					if req.Method != http.MethodPost || req.URL.String() != endpoint || req.Header.Get("Authorization") != "Bearer "+key {
						t.Fatal("provider received incorrect endpoint or authentication")
					}
					var payload chatRequest
					if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
						t.Fatalf("decode chat request: %v", err)
					}
					if payload.Model != model || !reflect.DeepEqual(payload.Messages, []chatMessage{{"system", postPrompt}, {"user", wrappedPost}}) ||
						!strings.Contains(string(payload.ResponseFormat), `"json_schema"`) ||
						(payload.Routing != nil && payload.Routing.RequireParameters) != wantRouting {
						t.Fatalf("unexpected request payload: %+v", payload)
					}
					return &http.Response{
						StatusCode: result.status,
						Body:       io.NopCloser(strings.NewReader(result.body)),
						Header:     http.Header{"Retry-After": {"60"}},
					}, nil
				})
				return chat
			}
			var providers []Provider
			if tt.primary.status != 0 {
				providers = append(providers, setup(NewOpenRouter("primary-key"), tt.primary, "primary-key", "openrouter/free", "https://openrouter.ai/api/v1/chat/completions", true))
			}
			if tt.backup.status != 0 {
				providers = append(providers, setup(NewGroq("backup-key"), tt.backup, "backup-key", "openai/gpt-oss-20b", "https://api.groq.com/openai/v1/chat/completions", false))
			}
			service := NewService(providers...)
			for range tt.summarize {
				if got := service.Summarize(context.Background(), post); got != tt.want {
					t.Fatalf("preview = %+v, want %+v", got, tt.want)
				}
			}
			if !reflect.DeepEqual(calls, tt.calls) {
				t.Fatalf("providers called %v, want %v", calls, tt.calls)
			}
		})
	}
}

func TestExcerptBoundsUnicodeText(t *testing.T) {
	post := strings.Repeat("猫", maxSummaryLength+1)
	got := NewService().Summarize(context.Background(), post)
	if !utf8.ValidString(got.Title) || !utf8.ValidString(got.Summary) ||
		utf8.RuneCountInString(got.Title) != maxTitleLength || utf8.RuneCountInString(got.Summary) != maxSummaryLength {
		t.Fatalf("unexpected preview lengths for Unicode input: %+v", got)
	}
}

func TestSummarizeThreadSendsAllPostsInOrder(t *testing.T) {
	provider := NewGroq("test-key")
	calls := 0
	provider.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		defer req.Body.Close()
		calls++
		var payload chatRequest
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		const expected = "<post>\nStart with a hypothesis.\n---\nMeasure &amp; compare.\n---\nThe final option won.\n</post>"
		if len(payload.Messages) != 2 || payload.Messages[1].Content != expected {
			t.Fatalf("unexpected request messages: %+v", payload.Messages)
		}
		body := `{"choices":[{"finish_reason":"stop","message":{"content":"{\"title\":\"The final option won the comparison\",\"summary\":\"The thread explains how the options were measured.\"}"}}]}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	posts := []string{"Start with a hypothesis.", " ", "Measure & compare.", "The final option won."}
	preview, ok := NewService(provider).SummarizeThread(context.Background(), posts)
	if !ok || preview.Title != "The final option won the comparison" || preview.Summary == "" || calls != 1 {
		t.Fatalf("preview=%+v success=%t calls=%d", preview, ok, calls)
	}
	if preview, ok := NewService().SummarizeThread(context.Background(), posts); ok || preview != (Preview{}) {
		t.Fatalf("thread unexpectedly used a local preview: %+v", preview)
	}
}
