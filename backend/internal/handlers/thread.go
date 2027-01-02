package handlers

import (
	"context"
	"errors"
	"net/http"
	"os"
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
	tagger     PostTagger
	imageDir   string
}

type postSummarizer interface {
	Summarize(context.Context, string) summary.Preview
	SummarizeThread(context.Context, []string) (summary.Preview, bool)
}

type PostTagger interface {
	Assign(context.Context, string, []string) []string
}

func NewThreadHandler(pool *pgxpool.Pool, x *xapi.Client, summarizer postSummarizer, tagger PostTagger, imageDir string) *ThreadHandler {
	return &ThreadHandler{Pool: pool, x: x, summarizer: summarizer, tagger: tagger, imageDir: imageDir}
}

func (h *ThreadHandler) ImportFeatures(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"external_post_tagging": h.tagger != nil})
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
		URL           string   `json:"url"`
		Tags          []string `json:"tags"`
		IncludeThread bool     `json:"include_thread"`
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
	tags, err := normalizeTags(req.Tags)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !req.IncludeThread && h.tagger != nil && len(tags) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tags are assigned automatically during import"})
		return
	}

	ctx := c.Request.Context()
	handle, postID := match[1], match[2]
	restored, err := db.RestoreThread(ctx, h.Pool, postID, req.IncludeThread)
	if err == nil {
		c.JSON(http.StatusOK, gin.H{"message": "Saved item restored", "thread": restored})
		return
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not check saved posts"})
		return
	}

	var saved bool
	if req.IncludeThread {
		saved, err = db.HasSavedXThread(ctx, h.Pool, postID)
	} else {
		saved, err = db.HasFetchedXPost(ctx, h.Pool, postID)
	}
	if err != nil {
		_ = c.Error(err)
		c.JSON(500, gin.H{"error": "Could not check saved posts"})
		return
	}
	if saved {
		c.JSON(409, gin.H{"error": "This post is already saved"})
		return
	}

	var fetched xapi.FetchedPost
	if req.IncludeThread {
		fetched.Thread, err = h.x.FetchThread(ctx, postID)
	} else {
		fetched, err = h.x.FetchPost(ctx, postID)
	}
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

	thread := fetched.Thread
	if thread.AuthorHandle == "" && handle != "" && !strings.EqualFold(handle, "i") {
		thread.AuthorHandle = "@" + handle
	}

	var preview summary.Preview
	summarized := true
	if req.IncludeThread {
		posts := make([]string, 0, len(thread.Posts))
		for _, member := range thread.Posts {
			posts = append(posts, member.Content)
		}
		preview, summarized = h.summarizer.SummarizeThread(ctx, posts)
		if !summarized {
			preview.Title = "X thread"
		}
	} else {
		preview = h.summarizer.Summarize(ctx, thread.Content)
	}
	thread.Title = preview.Title
	thread.Summary = preview.Summary
	thread.Tags = tags
	if !req.IncludeThread && h.tagger != nil {
		existingTags, err := db.ListTags(ctx, h.Pool)
		if err != nil {
			_ = c.Error(err)
		} else {
			thread.Tags = h.tagger.Assign(ctx, thread.Content, existingTags)
		}
	}

	photos, err := xapi.SaveLocalImages(h.imageDir, postID, fetched.Photos)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not save the X photos"})
		return
	}
	created, err := db.CreateThread(ctx, h.Pool, thread, photos)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(409, gin.H{"error": "This post is already saved"})
		return
	}
	if err != nil {
		_ = c.Error(err)
		c.JSON(500, gin.H{"error": "Could not save the X post"})
		return
	}

	message := "Post saved"
	switch {
	case created.ThreadPartial:
		message = "Partial thread saved"
	case len(created.Posts) > 1:
		message = "Thread saved"
	}
	if !summarized {
		message += ". AI summary unavailable."
	}
	c.JSON(201, gin.H{
		"message": message,
		"thread":  created,
	})
}

func (h *ThreadHandler) GetImage(c *gin.Context) {
	id, idErr := strconv.ParseInt(c.Param("id"), 10, 64)
	position, positionErr := strconv.Atoi(c.Param("position"))
	if idErr != nil || id <= 0 || positionErr != nil || position < 1 || position > 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid image ID"})
		return
	}
	image, err := db.GetThreadImage(c.Request.Context(), h.Pool, id, position)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Image not found"})
		return
	}
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load image"})
		return
	}
	file, err := xapi.OpenLocalImage(h.imageDir, image.Path)
	if errors.Is(err, os.ErrNotExist) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Image not found"})
		return
	}
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load image"})
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not read image file"})
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-cache")
	c.Header("Content-Type", image.ContentType)
	http.ServeContent(c.Writer, c.Request, info.Name(), info.ModTime(), file)
}

func (h *ThreadHandler) DeleteThread(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid item ID"})
		return
	}
	exists, err := db.DeleteThread(c.Request.Context(), h.Pool, id)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not delete the saved item"})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
		return
	}
	c.Status(http.StatusNoContent)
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

	tags, err := normalizeTags(req.Tags)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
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

func (h *ThreadHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid item ID"})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required,oneof=yet_to_visit working done"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item status"})
		return
	}

	status, err := db.UpdateThreadStatus(c.Request.Context(), h.Pool, id, req.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
		return
	}
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not save the item status"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": status})
}

func normalizeTags(input []string) ([]string, error) {
	tags := make([]string, 0, len(input))
	seen := make(map[string]bool, len(input))
	for _, tag := range input {
		tag = strings.TrimSpace(tag)
		if strings.ContainsAny(tag, "\x00\r\n") {
			return nil, errors.New("Each tag must fit on one line and contain no null characters")
		}
		key := strings.ToLower(tag)
		if tag != "" && !seen[key] {
			tags = append(tags, tag)
			seen[key] = true
		}
	}
	return tags, nil
}
