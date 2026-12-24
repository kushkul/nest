package xapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"nest-backend/internal/models"
)

var (
	ErrNotConfigured = errors.New("X post fetching is not configured")
	ErrUnavailable   = errors.New("This X post is unavailable or private")
	ErrAccess        = errors.New("X rejected the app's access. Check its API credentials and access")
	ErrCredits       = errors.New("The X app has insufficient API credits")
	ErrRateLimit     = errors.New("X is rate limiting requests. Try again later")
)

type Client struct {
	token                string
	includeAuthorProfile bool
	http                 *http.Client
}

func NewClient(token string, includeAuthorProfile bool) *Client {
	return &Client{
		token:                strings.TrimSpace(token),
		includeAuthorProfile: includeAuthorProfile,
		http: &http.Client{
			Timeout:       10 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

type postResponse struct {
	Data struct {
		ID                 string           `json:"id"`
		Text               string           `json:"text"`
		AuthorID           string           `json:"author_id"`
		CreatedAt          *time.Time       `json:"created_at"`
		PublicMetrics      map[string]int64 `json:"public_metrics"`
		EditHistoryPostIDs []string         `json:"edit_history_post_ids"`
		NotePost           struct {
			Text string `json:"text"`
		} `json:"note_post"`
	} `json:"data"`
	Includes struct {
		Users []struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Username string `json:"username"`
		} `json:"users"`
	} `json:"includes"`
	Errors []struct {
		Type string `json:"type"`
	} `json:"errors"`
}

func (c *Client) FetchPost(ctx context.Context, id string) (models.Thread, error) {
	if c.token == "" {
		return models.Thread{}, ErrNotConfigured
	}

	fields := url.Values{
		"post.fields": {"created_at,note_post,public_metrics"},
	}
	if c.includeAuthorProfile {
		fields.Set("expansions", "author_id")
		fields.Set("user.fields", "name,username")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.x.com/2/tweets/"+url.PathEscape(id)+"?"+fields.Encode(), nil)
	if err != nil {
		return models.Thread{}, fmt.Errorf("build X lookup request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return models.Thread{}, fmt.Errorf("request X post: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return models.Thread{}, ErrUnavailable
	case http.StatusTooManyRequests:
		return models.Thread{}, ErrRateLimit
	case http.StatusUnauthorized, http.StatusForbidden:
		return models.Thread{}, ErrAccess
	case http.StatusPaymentRequired:
		return models.Thread{}, ErrCredits
	default:
		return models.Thread{}, fmt.Errorf("X lookup returned HTTP %d", resp.StatusCode)
	}

	var result postResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		return models.Thread{}, fmt.Errorf("decode X post: %w", err)
	}
	post := result.Data
	if post.ID == "" {
		for _, problem := range result.Errors {
			switch problem.Type {
			case "https://api.x.com/2/problems/resource-not-found", "https://api.x.com/2/problems/not-authorized-for-resource":
				return models.Thread{}, ErrUnavailable
			}
		}
	}
	content := post.Text
	if post.NotePost.Text != "" {
		content = post.NotePost.Text
	}
	matchesID := post.ID == id || (post.ID != "" && slices.Contains(post.EditHistoryPostIDs, id))
	if !matchesID || content == "" || len(post.PublicMetrics) == 0 {
		return models.Thread{}, errors.New("X lookup did not return the requested post with public metrics")
	}

	thread := models.Thread{
		XID:           id,
		URL:           "https://x.com/i/web/status/" + id,
		Kind:          "post",
		Content:       content,
		Tags:          []string{},
		Status:        "yet_to_visit",
		PublishedAt:   post.CreatedAt,
		LikesCount:    post.PublicMetrics["like_count"],
		CommentsCount: post.PublicMetrics["reply_count"],
		ViewsCount:    post.PublicMetrics["impression_count"],
		PublicMetrics: post.PublicMetrics,
	}
	if c.includeAuthorProfile {
		for _, user := range result.Includes.Users {
			if user.ID == post.AuthorID {
				thread.AuthorName = user.Name
				if user.Username != "" {
					thread.AuthorHandle = "@" + user.Username
				}
				break
			}
		}
	}
	return thread, nil
}
