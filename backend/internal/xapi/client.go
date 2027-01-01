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
	Data     post `json:"data"`
	Includes struct {
		Posts  []post `json:"posts"`
		Tweets []post `json:"tweets"`
		Users  []struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Username string `json:"username"`
		} `json:"users"`
	} `json:"includes"`
	Errors []struct {
		Type string `json:"type"`
	} `json:"errors"`
}

type FetchedPost struct {
	models.Thread
	Photos []models.ImportedImage
}

func (c *Client) FetchPost(ctx context.Context, id string) (FetchedPost, error) {
	if c.token == "" {
		return FetchedPost{}, ErrNotConfigured
	}

	fields := url.Values{
		"post.fields": {"article_title,attachments,created_at,entities,note_post,public_metrics"},
		"expansions":  {"referenced_posts"},
	}
	if c.includeAuthorProfile {
		fields.Set("expansions", fields.Get("expansions")+",author_id")
		fields.Set("user.fields", "name,username")
	}
	resp, err := c.get(ctx, "/2/tweets/"+url.PathEscape(id), fields)
	if err != nil {
		return FetchedPost{}, fmt.Errorf("request X post: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return FetchedPost{}, ErrUnavailable
	case http.StatusTooManyRequests:
		return FetchedPost{}, ErrRateLimit
	case http.StatusUnauthorized, http.StatusForbidden:
		return FetchedPost{}, ErrAccess
	case http.StatusPaymentRequired:
		return FetchedPost{}, ErrCredits
	default:
		return FetchedPost{}, fmt.Errorf("X lookup returned HTTP %d", resp.StatusCode)
	}

	var result postResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		return FetchedPost{}, fmt.Errorf("decode X post: %w", err)
	}
	post := result.Data
	if post.ID == "" {
		for _, problem := range result.Errors {
			switch problem.Type {
			case "https://api.x.com/2/problems/resource-not-found", "https://api.x.com/2/problems/not-authorized-for-resource":
				return FetchedPost{}, ErrUnavailable
			}
		}
	}
	matchesID := post.ID == id || (post.ID != "" && slices.Contains(post.EditHistoryPostIDs, id))
	if !matchesID || len(post.PublicMetrics) == 0 {
		return FetchedPost{}, errors.New("X lookup did not return the requested post with public metrics")
	}

	thread := models.Thread{
		XID:           id,
		URL:           postURL(id),
		Kind:          "post",
		Content:       post.content(),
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
	attachments, photos := c.fetchAttachments(ctx, id, result, true)
	thread.Attachments = attachments
	return FetchedPost{Thread: thread, Photos: photos}, nil
}

func (c *Client) get(ctx context.Context, path string, fields url.Values) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.x.com"+path+"?"+fields.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	return c.http.Do(req)
}
