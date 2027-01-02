package main

import (
	"context"
	"flag"
	"log"
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"nest-backend/internal/db"
	"nest-backend/internal/handlers"
	"nest-backend/internal/summary"
	"nest-backend/internal/tagging"
	"nest-backend/internal/xapi"
	"nest-backend/migrations"
)

func main() {
	flagsPath := flag.String("feature-flags", "", "feature flags JSON file (defaults to feature-flags.json in the working directory)")
	flag.Parse()
	features, err := loadFeatureFlags(*flagsPath)
	if err != nil {
		log.Fatalf("failed to load feature flags: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")
	pool, err := db.Connect(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := migrations.Apply(context.Background(), pool); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}
	imageDir := os.Getenv("NEST_ASSETS_DIR")
	if imageDir == "" {
		imageDir = "assets"
	}
	importLocalXImages(context.Background(), pool, imageDir)

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	xClient := xapi.NewClient(os.Getenv("X_BEARER_TOKEN"), features.XFetchAuthorProfile)
	summarizer, tagger := newInferenceServices(features)
	threadHandler := handlers.NewThreadHandler(pool, xClient, summarizer, tagger, imageDir)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	router.GET("/api/threads", threadHandler.ListThreads)
	router.GET("/api/features", threadHandler.ImportFeatures)
	router.GET("/api/threads/search", threadHandler.SearchThreads)
	router.GET("/api/threads/:id/images/:position", threadHandler.GetImage)
	router.POST("/api/threads/fetch", threadHandler.FetchThread)
	router.PUT("/api/threads/:id/tags", threadHandler.UpdateTags)
	router.PUT("/api/threads/:id/status", threadHandler.UpdateStatus)
	router.DELETE("/api/threads/:id", threadHandler.DeleteThread)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

func newInferenceServices(features featureFlags) (*summary.Service, handlers.PostTagger) {
	var summaryProviders []summary.Provider
	var providers []*summary.ChatProvider
	if features.ExternalPostSummarization || features.ExternalPostTagging {
		if key := strings.TrimSpace(os.Getenv("OPENROUTER_API_KEY")); key != "" {
			providers = append(providers, summary.NewOpenRouter(key))
		}
		if key := strings.TrimSpace(os.Getenv("GROQ_API_KEY")); key != "" {
			providers = append(providers, summary.NewGroq(key))
		}
	}
	var tagProviders []tagging.Provider
	for _, provider := range providers {
		if features.ExternalPostSummarization {
			summaryProviders = append(summaryProviders, provider)
		}
		if features.ExternalPostTagging {
			tagProviders = append(tagProviders, provider)
		}
	}
	if features.ExternalPostSummarization {
		if key := strings.TrimSpace(os.Getenv("OPENAI_API_KEY")); key != "" {
			summaryProviders = append(summaryProviders, summary.NewOpenAI(key, os.Getenv("OPENAI_SUMMARY_MODEL")))
		}
	}
	var tagger handlers.PostTagger
	if len(tagProviders) > 0 {
		tagger = tagging.NewService(tagProviders...)
	}
	return summary.NewService(summaryProviders...), tagger
}
