package handlers

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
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
	threads, err := db.ListThreads(context.Background(), h.Pool)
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

	threads, err := db.SearchThreads(context.Background(), h.Pool, query)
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

	thread := buildThreadFromURL(trimmedURL)
	created, err := db.CreateThread(context.Background(), h.Pool, thread)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to save fetched thread: %v", err)})
		return
	}

	c.JSON(201, gin.H{
		"message": "Thread fetched and saved successfully",
		"thread":  created,
	})
}

func buildThreadFromURL(rawURL string) models.Thread {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		parsedURL = &url.URL{Path: rawURL}
	}

	path := strings.Trim(parsedURL.Path, "/")
	parts := strings.Split(path, "/")
	authorHandle := "@unknown"
	if len(parts) >= 2 {
		authorHandle = "@" + parts[0]
	}

	return models.Thread{
		XID:          "x-" + strings.ReplaceAll(strings.TrimSpace(rawURL), "/", "-"),
		AuthorName:   "Imported from X",
		AuthorHandle: authorHandle,
		URL:          rawURL,
		Title:        "Imported X thread",
		Summary:      "This thread was fetched from X and saved to the database.",
		Content:      "Placeholder content pending real X API integration.",
		Category:     "engineering",
		Saved:        true,
		Status:       "yet_to_visit",
		LikesCount:   0,
		CommentsCount: 0,
		ViewsCount:   0,
	}
}
