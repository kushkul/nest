package summary

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxResponseBytes = 128 << 10
const defaultOpenAIModel = "gpt-6-luna"

var errCoolingDown = errors.New("provider is rate limited")
var postTextEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// Each provider uses this Chat Completions response format for previews.
const previewFormat = `{
  "type": "json_schema",
  "json_schema": {
    "name": "post_preview",
    "strict": true,
    "schema": {
      "type": "object",
      "properties": {"title": {"type": "string"}, "summary": {"type": "string"}},
      "required": ["title", "summary"],
      "additionalProperties": false
    }
  }
}`

type ChatProvider struct {
	name            string
	endpoint        string
	model           string
	key             string
	client          *http.Client
	routing         *providerRouting
	reasoningEffort string

	mu      sync.Mutex
	retryAt time.Time
}

type providerRouting struct {
	RequireParameters bool `json:"require_parameters"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model               string           `json:"model"`
	Messages            []chatMessage    `json:"messages"`
	ResponseFormat      json.RawMessage  `json:"response_format"`
	MaxCompletionTokens int              `json:"max_completion_tokens"`
	Routing             *providerRouting `json:"provider,omitempty"`
	ReasoningEffort     string           `json:"reasoning_effort,omitempty"`
}

func NewOpenAI(key, model string) *ChatProvider {
	model = strings.TrimSpace(model)
	if model == "" {
		model = defaultOpenAIModel
	}
	provider := &ChatProvider{
		name: "OpenAI", endpoint: "https://api.openai.com/v1/chat/completions",
		model: model, key: key, client: newHTTPClient(),
	}
	if model == defaultOpenAIModel {
		provider.reasoningEffort = "none"
	}
	return provider
}

func NewOpenRouter(key string) *ChatProvider {
	return &ChatProvider{
		name: "OpenRouter", endpoint: "https://openrouter.ai/api/v1/chat/completions",
		model: "openrouter/free", key: key, client: newHTTPClient(),
		routing: &providerRouting{RequireParameters: true},
	}
}

func NewGroq(key string) *ChatProvider {
	return &ChatProvider{
		name: "Groq", endpoint: "https://api.groq.com/openai/v1/chat/completions",
		model: "openai/gpt-oss-20b", key: key, client: newHTTPClient(),
	}
}

func newHTTPClient() *http.Client {
	return &http.Client{
		Timeout:       5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func (p *ChatProvider) Name() string { return p.name }

func (p *ChatProvider) Generate(ctx context.Context, post string) (Preview, error) {
	input := "<post>\n" + postTextEscaper.Replace(post) + "\n</post>"
	result, err := p.Complete(ctx, postPrompt, input, previewFormat)
	if err != nil {
		return Preview{}, err
	}
	var fields map[string]string
	if json.Unmarshal([]byte(result), &fields) != nil || len(fields) != 2 {
		return Preview{}, errors.New("invalid preview JSON")
	}
	return Preview{Title: fields["title"], Summary: fields["summary"]}, nil
}

func (p *ChatProvider) Complete(ctx context.Context, prompt, input, format string) (string, error) {
	p.mu.Lock()
	coolingDown := time.Now().Before(p.retryAt)
	p.mu.Unlock()
	if coolingDown {
		return "", errCoolingDown
	}

	payload, err := json.Marshal(chatRequest{
		Model: p.model,
		Messages: []chatMessage{
			{Role: "system", Content: prompt},
			{Role: "user", Content: input},
		},
		ResponseFormat:      json.RawMessage(format),
		MaxCompletionTokens: 1024,
		Routing:             p.routing,
		ReasoningEffort:     p.reasoningEffort,
	})
	if err != nil {
		return "", fmt.Errorf("encode chat request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("build chat request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+p.key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		// Transport errors can include request headers or other provider details.
		if errors.Is(err, context.DeadlineExceeded) {
			return "", errors.New("chat request timed out")
		}
		return "", errors.New("chat request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		retryAt := rateLimitRetryAt(time.Now(), resp.Header.Get("Retry-After"))
		p.mu.Lock()
		if retryAt.After(p.retryAt) {
			p.retryAt = retryAt
		}
		p.mu.Unlock()
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("chat request returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil || len(body) > maxResponseBytes {
		return "", errors.New("could not read chat response")
	}
	var completion struct {
		Choices []struct {
			FinishReason string      `json:"finish_reason"`
			Message      chatMessage `json:"message"`
		} `json:"choices"`
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(body, &completion) != nil {
		return "", errors.New("invalid chat response")
	}
	if (len(completion.Error) != 0 && string(completion.Error) != "null") ||
		len(completion.Choices) == 0 || completion.Choices[0].FinishReason != "stop" {
		return "", errors.New("chat response did not complete")
	}
	return completion.Choices[0].Message.Content, nil
}

func rateLimitRetryAt(now time.Time, header string) time.Time {
	const maxWait = 24 * time.Hour
	if seconds, err := strconv.ParseInt(header, 10, 64); err == nil && seconds >= 0 {
		return now.Add(time.Duration(min(seconds, int64(maxWait/time.Second))) * time.Second)
	}
	if retryAt, err := http.ParseTime(header); err == nil && retryAt.After(now) {
		return now.Add(min(retryAt.Sub(now), maxWait))
	}
	return now.Add(time.Minute)
}
