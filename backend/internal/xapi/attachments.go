package xapi

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
	"time"

	"nest-backend/internal/models"
)

type post struct {
	ID                  string           `json:"id"`
	Text                string           `json:"text"`
	AuthorID            string           `json:"author_id"`
	CreatedAt           *time.Time       `json:"created_at"`
	PublicMetrics       map[string]int64 `json:"public_metrics"`
	EditHistoryPostIDs  []string         `json:"edit_history_post_ids"`
	ConversationID      string           `json:"conversation_id"`
	InReplyToUserID     string           `json:"in_reply_to_user_id"`
	EditHistoryTweetIDs []string         `json:"edit_history_tweet_ids"`
	NotePost            postNote         `json:"note_post"`
	NoteTweet           postNote         `json:"note_tweet"`
	Entities            postEntities     `json:"entities"`
	ReferencedPosts     []postReference  `json:"referenced_posts"`
	ReferencedTweets    []postReference  `json:"referenced_tweets"`
	ArticleTitle        json.RawMessage  `json:"article_title"`
	Attachments         struct {
		MediaKeys []string `json:"media_keys"`
	} `json:"attachments"`
}

type postNote struct {
	Text     string       `json:"text"`
	Entities postEntities `json:"entities"`
}

type postEntities struct {
	URLs []struct {
		URL         string `json:"url"`
		ExpandedURL string `json:"expanded_url"`
		UnwoundURL  string `json:"unwound_url"`
		MediaKey    string `json:"media_key"`
	} `json:"urls"`
}

type postReference struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

var postIDPattern = regexp.MustCompile(`^[0-9]{1,19}$`)
var imageKeyPattern = regexp.MustCompile(`^3_[0-9]+$`)

func postURL(id string) string {
	return "https://x.com/i/web/status/" + id
}

func (p post) content() string {
	if p.NotePost.Text != "" {
		return p.NotePost.Text
	}
	if p.NoteTweet.Text != "" {
		return p.NoteTweet.Text
	}
	return p.Text
}

func (c *Client) fetchAttachments(ctx context.Context, id string, response postResponse, downloadPhotos bool) ([]models.PostAttachment, []models.ImportedImage) {
	p := response.Data
	var attachments []models.PostAttachment
	quotedIDs := make(map[string]bool)
	for _, reference := range append(p.ReferencedPosts, p.ReferencedTweets...) {
		if reference.Type != "quoted" || !postIDPattern.MatchString(reference.ID) || quotedIDs[reference.ID] {
			continue
		}
		quotedIDs[reference.ID] = true
		quote := models.PostAttachment{Kind: "quote", URL: postURL(reference.ID)}
		for _, included := range append(response.Includes.Posts, response.Includes.Tweets...) {
			if included.ID == reference.ID {
				quote.Text = strings.TrimSpace(included.content())
				break
			}
		}
		attachments = append(attachments, quote)
	}

	var imageKeys []string
	videoCount := 0
	seenKeys := make(map[string]bool)
	for _, key := range p.Attachments.MediaKeys {
		if seenKeys[key] {
			continue
		}
		seenKeys[key] = true
		switch {
		case imageKeyPattern.MatchString(key):
			imageKeys = append(imageKeys, key)
		case isVideoKey(key):
			videoCount++
		}
	}
	photoOnly := len(seenKeys) == len(imageKeys)
	var photos []models.ImportedImage
	if downloadPhotos {
		if len(imageKeys) > maxImagesPerPost {
			attachments = append(attachments, models.PostAttachment{Kind: "more_photos", URL: postURL(id)})
			imageKeys = imageKeys[:maxImagesPerPost]
		}
		photos = c.downloadImages(ctx, id, imageKeys, photoOnly)
		if len(photos) < len(imageKeys) {
			attachments = append(attachments, models.PostAttachment{Kind: "photos_unavailable"})
		}
	} else if len(imageKeys) > 0 {
		attachments = append(attachments, models.PostAttachment{Kind: "photo_link", URL: postURL(id)})
	}

	seenURLs := make(map[string]bool)
	linkedVideos := 0
	linkedArticle := false
	noteEntities := p.NotePost.Entities
	if p.NotePost.Text == "" {
		noteEntities = p.NoteTweet.Entities
	}
	for _, entity := range append(p.Entities.URLs, noteEntities.URLs...) {
		link := firstWebURL(entity.UnwoundURL, entity.ExpandedURL, entity.URL)
		if link == nil || seenURLs[link.String()] {
			continue
		}
		seenURLs[link.String()] = true
		host := strings.ToLower(link.Hostname())
		path := strings.ToLower(link.Path)
		kind := "link"
		switch {
		case host == "pic.twitter.com" || imageKeyPattern.MatchString(entity.MediaKey) || strings.HasPrefix(entity.MediaKey, "16_"):
			continue
		case isXHost(host) && (strings.HasPrefix(path, "/i/spaces/") || strings.Contains(path, "/voice/") || strings.Contains(path, "/photo/")):
			continue
		case isXHost(host) && strings.HasPrefix(path, "/i/article/"):
			kind = "article"
			linkedArticle = true
		case isXHost(host) && strings.HasPrefix(path, "/i/broadcasts/"):
			kind = "broadcast"
		case host == "video.twimg.com" || (isXHost(host) && strings.Contains(path, "/video/")):
			kind = "video"
			linkedVideos++
		case entity.MediaKey != "":
			continue
		case isXHost(host) && quotedIDs[statusID(path)]:
			continue
		}
		attachments = append(attachments, models.PostAttachment{Kind: kind, URL: link.String()})
	}
	if linkedVideos < videoCount {
		note := "An additional video is attached to this post."
		if videoCount-linkedVideos > 1 {
			note = "Additional videos are attached to this post."
		}
		attachments = append(attachments, models.PostAttachment{Kind: "video", URL: postURL(id), Text: note})
	}
	if !linkedArticle && hasArticleTitle(p.ArticleTitle) {
		attachments = append(attachments, models.PostAttachment{Kind: "article", URL: postURL(id)})
	}
	return attachments, photos
}

func isVideoKey(key string) bool {
	return strings.HasPrefix(key, "7_") || strings.HasPrefix(key, "13_")
}

func firstWebURL(candidates ...string) *url.URL {
	for _, candidate := range candidates {
		link, err := url.Parse(candidate)
		if err == nil && (link.Scheme == "https" || link.Scheme == "http") && link.Hostname() != "" && link.User == nil {
			return link
		}
	}
	return nil
}

func isXHost(host string) bool {
	return host == "x.com" || strings.HasSuffix(host, ".x.com") ||
		host == "twitter.com" || strings.HasSuffix(host, ".twitter.com")
}

func statusID(path string) string {
	_, suffix, ok := strings.Cut(path, "/status/")
	if !ok {
		return ""
	}
	id, _, _ := strings.Cut(suffix, "/")
	return id
}

func hasArticleTitle(raw json.RawMessage) bool {
	switch string(raw) {
	case "", "null", "\"\"", "{}":
		return false
	default:
		return true
	}
}
