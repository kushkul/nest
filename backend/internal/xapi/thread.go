package xapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"nest-backend/internal/models"
)

const (
	threadPageSize = "10"
	threadMaxPages = 2
)

func threadFields() url.Values {
	return url.Values{
		"tweet.fields": {"attachments,author_id,conversation_id,created_at,entities,in_reply_to_user_id,note_tweet,public_metrics,referenced_tweets"},
	}
}

func (c *Client) FetchThread(ctx context.Context, selectedID string) (models.Thread, error) {
	if c.token == "" {
		return models.Thread{}, ErrNotConfigured
	}

	var lookup postResponse
	if err := c.readThreadResponse(ctx, "/2/tweets/"+url.PathEscape(selectedID), threadFields(), &lookup); err != nil {
		return models.Thread{}, err
	}
	selected := lookup.Data
	edited := slices.Contains(selected.EditHistoryPostIDs, selectedID) || slices.Contains(selected.EditHistoryTweetIDs, selectedID)
	if selected.ID == "" || (selected.ID != selectedID && !edited) {
		return models.Thread{}, ErrUnavailable
	}
	if !postIDPattern.MatchString(selected.ConversationID) || !postIDPattern.MatchString(selected.AuthorID) {
		return models.Thread{}, fmt.Errorf("X did not return the conversation and author IDs")
	}

	search := "/2/tweets/search/all"
	if conversationIsRecent(selected.ConversationID, time.Now()) {
		search = "/2/tweets/search/recent"
	}
	fields := threadFields()
	fields.Set("query", "conversation_id:"+selected.ConversationID+" from:"+selected.AuthorID)
	fields.Set("max_results", threadPageSize)

	candidates := map[string]post{selected.ID: selected}
	partial := false
	for page := 0; page < threadMaxPages; page++ {
		var result struct {
			Data []post `json:"data"`
			Meta struct {
				NextToken string `json:"next_token"`
			} `json:"meta"`
			Errors []json.RawMessage `json:"errors"`
		}
		if err := c.readThreadResponse(ctx, search, fields, &result); err != nil {
			if page == 0 {
				return models.Thread{}, err
			}
			slog.Warn("X thread page lookup failed", "post_id", selectedID, "error", err)
			partial = true
			break
		}
		for _, candidate := range result.Data {
			if candidate.AuthorID == selected.AuthorID && candidate.ConversationID == selected.ConversationID &&
				postIDPattern.MatchString(candidate.ID) && candidate.ID != selected.ID {
				candidates[candidate.ID] = candidate
			}
		}
		partial = partial || len(result.Errors) > 0 || (page == threadMaxPages-1 && result.Meta.NextToken != "")
		if result.Meta.NextToken == "" {
			break
		}
		fields.Set("next_token", result.Meta.NextToken)
	}

	chain, hasGap := sameAuthorChain(selected, candidates)
	root := chain[0]
	thread := models.Thread{
		XID: root.ID, URL: postURL(root.ID), Kind: "thread", Content: root.content(),
		Status: "yet_to_visit", PublishedAt: root.CreatedAt,
		LikesCount: root.PublicMetrics["like_count"], CommentsCount: root.PublicMetrics["reply_count"],
		ViewsCount: root.PublicMetrics["impression_count"], PublicMetrics: root.PublicMetrics,
		SelectedPost: selected.ID, ThreadPartial: partial || hasGap,
	}
	if len(chain) == 1 && !thread.ThreadPartial {
		thread.Kind = "post"
	}
	for _, member := range chain {
		attachments, _ := c.fetchAttachments(ctx, member.ID, postResponse{Data: member}, false)
		thread.Posts = append(thread.Posts, models.ThreadPost{
			ID: member.ID, URL: postURL(member.ID), Content: member.content(),
			PublishedAt: member.CreatedAt, Attachments: attachments,
		})
	}
	return thread, nil
}

func conversationIsRecent(id string, now time.Time) bool {
	value, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return false
	}
	created := time.UnixMilli(int64(value>>22) + 1288834974657)
	return !created.Before(now.Add(-7 * 24 * time.Hour))
}

func sameAuthorChain(selected post, candidates map[string]post) ([]post, bool) {
	chain := []post{selected}
	visited := map[string]bool{selected.ID: true}
	partial := false
	for previous := selected; previous.replyTo() != ""; {
		parent, ok := candidates[previous.replyTo()]
		if !ok {
			partial = previous.InReplyToUserID == "" || previous.InReplyToUserID == selected.AuthorID
			break
		}
		if visited[parent.ID] {
			partial = true
			break
		}
		visited[parent.ID] = true
		chain = append(chain, parent)
		previous = parent
	}
	slices.Reverse(chain)

	children := make(map[string][]post)
	for _, candidate := range candidates {
		if parentID := candidate.replyTo(); parentID != "" {
			children[parentID] = append(children[parentID], candidate)
			if _, available := candidates[parentID]; !available && candidate.InReplyToUserID == selected.AuthorID {
				partial = true
			}
		}
	}
	for _, ancestor := range chain[:len(chain)-1] {
		partial = partial || len(children[ancestor.ID]) > 1
	}
	for current := selected; len(children[current.ID]) > 0; {
		continuations := children[current.ID]
		partial = partial || len(continuations) > 1
		// Snowflake IDs increase with creation time. Prefer the earliest continuation.
		next := continuations[0]
		for _, option := range continuations[1:] {
			if len(option.ID) < len(next.ID) || (len(option.ID) == len(next.ID) && option.ID < next.ID) {
				next = option
			}
		}
		if visited[next.ID] {
			partial = true
			break
		}
		visited[next.ID] = true
		chain = append(chain, next)
		current = next
	}
	return chain, partial
}

func (p post) replyTo() string {
	for _, reference := range append(p.ReferencedPosts, p.ReferencedTweets...) {
		if reference.Type == "replied_to" {
			return reference.ID
		}
	}
	return ""
}

func (c *Client) readThreadResponse(ctx context.Context, path string, fields url.Values, target any) error {
	resp, err := c.get(ctx, path, fields)
	if err != nil {
		return fmt.Errorf("request X conversation: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(target); err != nil {
			return fmt.Errorf("decode X conversation: %w", err)
		}
		return nil
	case http.StatusNotFound:
		return ErrUnavailable
	case http.StatusTooManyRequests:
		return ErrRateLimit
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrAccess
	case http.StatusPaymentRequired:
		return ErrCredits
	default:
		return fmt.Errorf("X conversation lookup returned HTTP %d", resp.StatusCode)
	}
}
