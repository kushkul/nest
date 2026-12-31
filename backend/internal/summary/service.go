package summary

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxTitleLength   = 100
	maxSummaryLength = 240
)

type Preview struct {
	Title   string `json:"title"`
	Summary string `json:"summary"`
}

type Provider interface {
	Name() string
	Generate(ctx context.Context, post string) (Preview, error)
}

type Service struct {
	providers []Provider
}

func NewService(providers ...Provider) *Service {
	return &Service{providers: append([]Provider(nil), providers...)}
}

func (s *Service) Summarize(ctx context.Context, post string) Preview {
	if preview, ok := s.providerPreview(ctx, post); ok {
		return preview
	}
	return excerpt(post)
}

func (s *Service) SummarizeThread(ctx context.Context, posts []string) (Preview, bool) {
	text := make([]string, 0, len(posts))
	for _, post := range posts {
		if trimmed := strings.TrimSpace(post); trimmed != "" {
			text = append(text, trimmed)
		}
	}
	return s.providerPreview(ctx, strings.Join(text, "\n---\n"))
}

func (s *Service) providerPreview(ctx context.Context, text string) (Preview, bool) {
	if strings.TrimSpace(text) == "" {
		return Preview{}, false
	}
	for _, provider := range s.providers {
		if ctx.Err() != nil {
			break
		}
		preview, err := provider.Generate(ctx, text)
		if err == nil {
			if validField(preview.Title, maxTitleLength) && validField(preview.Summary, maxSummaryLength) {
				return Preview{Title: strings.TrimSpace(preview.Title), Summary: strings.TrimSpace(preview.Summary)}, true
			}
			err = errors.New("invalid preview fields")
		}
		if ctx.Err() == nil && !errors.Is(err, errCoolingDown) {
			slog.Warn("post summarization failed", "provider", provider.Name(), "error", err)
		}
	}
	return Preview{}, false
}

func validField(text string, limit int) bool {
	trimmed := strings.TrimSpace(text)
	return trimmed != "" && !strings.ContainsAny(text, "\x00\r\n\u0085\u2028\u2029") && utf8.RuneCountInString(trimmed) <= limit
}

func excerpt(post string) Preview {
	clean := strings.TrimSpace(strings.ReplaceAll(post, "\x00", ""))
	if clean == "" {
		return Preview{Title: "X post", Summary: "No text available."}
	}
	firstLine, remainder, _ := strings.Cut(clean, "\n")
	title := clip(strings.Join(strings.Fields(firstLine), " "), maxTitleLength)
	if strings.TrimSpace(remainder) == "" {
		remainder = clean
	}
	return Preview{Title: title, Summary: clip(strings.Join(strings.Fields(remainder), " "), maxSummaryLength)}
}

func clip(text string, limit int) string {
	characters := []rune(text)
	if len(characters) <= limit {
		return text
	}
	prefix := string(characters[:limit-1])
	if space := strings.LastIndexFunc(prefix, unicode.IsSpace); space >= len(prefix)/2 {
		prefix = prefix[:space]
	}
	return prefix + "…"
}
