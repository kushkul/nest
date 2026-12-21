package handlers

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"nest-backend/internal/db"
	"nest-backend/internal/models"
)

type ThreadHandler struct {
	Pool *pgxpool.Pool
}

func NewThreadHandler(pool *pgxpool.Pool) *ThreadHandler {
	return &ThreadHandler{Pool: pool}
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

	thread, ok := buildThreadFromURL(trimmedURL)
	if !ok {
		c.JSON(400, gin.H{"error": "Enter an X or Twitter post URL"})
		return
	}

	created, err := db.CreateThread(c.Request.Context(), h.Pool, thread)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(409, gin.H{"error": "This thread is already saved"})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to save fetched thread: %v", err)})
		return
	}

	c.JSON(201, gin.H{
		"message": "Thread fetched and saved successfully",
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

var postURLPattern = regexp.MustCompile(`(?i)^https?://(?:www\.|mobile\.)?(?:x\.com|twitter\.com)/(?:([a-z0-9_]+)/|i/web/)status/([0-9]+)(?:[/?#]|$)`)

func buildThreadFromURL(rawURL string) (models.Thread, bool) {
	matches := postURLPattern.FindStringSubmatch(rawURL)
	if matches == nil {
		return models.Thread{}, false
	}

	authorHandle := "@unknown"
	if matches[1] != "" {
		authorHandle = "@" + matches[1]
	}

	return models.Thread{
		XID:          matches[2],
		AuthorName:   "Imported from X",
		AuthorHandle: authorHandle,
		URL:          "https://x.com/i/web/status/" + matches[2],
		Kind:         "post",
		Title:        "Imported X thread",
		Summary:      "This thread was fetched from X and saved to the database.",
		Content:      "Placeholder content pending real X API integration.",
		Tags:         []string{"engineering"},
		Status:       "yet_to_visit",
	}, true
}
