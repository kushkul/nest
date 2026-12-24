package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"nest-backend/internal/db"
	"nest-backend/internal/handlers"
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

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	xClient := xapi.NewClient(os.Getenv("X_BEARER_TOKEN"), features.XFetchAuthorProfile)
	threadHandler := handlers.NewThreadHandler(pool, xClient)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	router.GET("/api/threads", threadHandler.ListThreads)
	router.GET("/api/threads/search", threadHandler.SearchThreads)
	router.POST("/api/threads/fetch", threadHandler.FetchThread)
	router.PUT("/api/threads/:id/tags", threadHandler.UpdateTags)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
