package handlers

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"nest-backend/internal/db"
	"nest-backend/internal/models"
	"nest-backend/internal/summary"
	"nest-backend/internal/xapi"
)

type ThreadHandler struct {
	Pool       *pgxpool.Pool
	x          *xapi.Client
	summarizer postSummarizer
}

type postSummarizer interface {
	Summarize(context.Context, string) summary.Preview
}

func NewThreadHandler(pool *pgxpool.Pool, x *xapi.Client, summarizer postSummarizer) *ThreadHandler {
	return &ThreadHandler{Pool: pool, x: x, summarizer: summarizer}
}

func (h *ThreadHandler) ListThreads(c *gin.Context) {
	threads, err := db.ListThreads(c.Request.Context(), h.Pool)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, threads)
}

func (h *ThreadHandler) SearchThreads(c *gin.Context) {
	query := strings.TrimSpace(c.Query("q"))
	if query == "" {
		c.JSON(200, []models.Thread{})
		return
	}

	threads, err := db.SearchThreads(c.Request.Context(), h.Pool, query)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, threads)
}

var postURLPattern = regexp.MustCompile(`(?i)^https?://(?:www\.|mobile\.)?(?:x\.com|twitter\.com)/(?:([a-z0-9_]+)|i/web)/status/([0-9]{1,19})(?:[/?#]|$)`)

func (h *ThreadHandler) FetchThread(c *gin.Context) {
	var req struct {
		URL string `json:"url"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "invalid request body"})
		return
	}

	trimmedURL := strings.TrimSpace(req.URL)
	if trimmedURL == "" {
		c.JSON(400, gin.H{"error": "url is required"})
		return
	}

	match := postURLPattern.FindStringSubmatch(trimmedURL)
	if match == nil {
		c.JSON(400, gin.H{"error": "Enter an X or Twitter post URL"})
		return
	}

	ctx := c.Request.Context()
	handle, postID := match[1], match[2]
	saved, err := db.HasFetchedXPost(ctx, h.Pool, postID)
	if err != nil {
		_ = c.Error(err)
		c.JSON(500, gin.H{"error": "Could not check saved posts"})
		return
	}
	if saved {
		c.JSON(409, gin.H{"error": "This post is already saved"})
		return
	}

	thread, err := h.x.FetchPost(ctx, postID)
	if err != nil {
		switch {
		case errors.Is(err, xapi.ErrUnavailable):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, xapi.ErrNotConfigured), errors.Is(err, xapi.ErrAccess),
			errors.Is(err, xapi.ErrCredits), errors.Is(err, xapi.ErrRateLimit):
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		default:
			_ = c.Error(err)
			c.JSON(http.StatusBadGateway, gin.H{"error": "Could not fetch the post from X. Try again later"})
		}
		return
	}

	if thread.AuthorHandle == "" && handle != "" && !strings.EqualFold(handle, "i") {
		thread.AuthorHandle = "@" + handle
	}

	preview := h.summarizer.Summarize(ctx, thread.Content)
	thread.Title = preview.Title
	thread.Summary = preview.Summary

	created, err := db.CreateThread(ctx, h.Pool, thread)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(409, gin.H{"error": "This post is already saved"})
		return
	}
	if err != nil {
		_ = c.Error(err)
		c.JSON(500, gin.H{"error": "Could not save the X post"})
		return
	}

	c.JSON(201, gin.H{
		"message": "Post saved",
		"thread":  created,
	})
}

func (h *ThreadHandler) UpdateTags(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(400, gin.H{"error": "invalid item ID"})
		return
	}

	var req struct {
		Tags []string `json:"tags" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "tags must be an array"})
		return
	}

	tags := make([]string, 0, len(req.Tags))
	seen := make(map[string]bool, len(req.Tags))
	for _, tag := range req.Tags {
		tag = strings.TrimSpace(tag)
		if strings.ContainsAny(tag, "\x00\r\n") {
			c.JSON(400, gin.H{"error": "Each tag must fit on one line and contain no null characters"})
			return
		}
		key := strings.ToLower(tag)
		if tag != "" && !seen[key] {
			tags = append(tags, tag)
			seen[key] = true
		}
	}

	thread, err := db.UpdateThreadTags(c.Request.Context(), h.Pool, id, tags)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(404, gin.H{"error": "item not found"})
		return
	}
	if err != nil {
		_ = c.Error(err)
		c.JSON(500, gin.H{"error": "Could not save tags"})
		return
	}
	c.JSON(200, thread)
}
