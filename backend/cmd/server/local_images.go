package main

import (
	"context"
	"errors"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"nest-backend/internal/db"
	"nest-backend/internal/xapi"
)

func importLocalXImages(ctx context.Context, pool *pgxpool.Pool, imageDir string) {
	const root = "x-images"
	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if err != nil {
		log.Printf("read local X image folder: %v", err)
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if err := importLocalXPostImages(ctx, pool, root, imageDir, entry.Name()); err != nil {
			log.Printf("import local X images for %s: %v", entry.Name(), err)
		}
	}
}

func importLocalXPostImages(ctx context.Context, pool *pgxpool.Pool, root, imageDir, postID string) error {
	id, err := db.ThreadForLocalXImages(ctx, pool, postID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	images, err := xapi.ReadLocalImages(root, postID)
	if err != nil || len(images) == 0 {
		return err
	}
	files, err := xapi.SaveLocalImages(imageDir, postID, images)
	if err != nil {
		return err
	}
	return db.ImportLocalXImages(ctx, pool, id, files)
}
