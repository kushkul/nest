package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"nest-backend/internal/models"
)

type ThreadDB struct {
	Pool *pgxpool.Pool
}

func Connect(ctx context.Context, connString string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("failed to create pgx pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	return pool, nil
}

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	query := `
		CREATE TABLE IF NOT EXISTS threads (
			id SERIAL PRIMARY KEY,
			x_id VARCHAR(255),
			author_name VARCHAR(255),
			author_handle VARCHAR(255),
			url TEXT NOT NULL,
			title TEXT,
			content TEXT,
			summary TEXT,
			category VARCHAR(100),
			saved BOOLEAN NOT NULL DEFAULT FALSE,
			status VARCHAR(100) NOT NULL DEFAULT 'yet_to_visit',
			likes_count INTEGER NOT NULL DEFAULT 0,
			comments_count INTEGER NOT NULL DEFAULT 0,
			views_count INTEGER NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`

	_, err := pool.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to create threads table: %w", err)
	}

	indexQuery := `
		CREATE INDEX IF NOT EXISTS idx_threads_search
		ON threads USING GIN (to_tsvector('english', coalesce(title, '') || ' ' || coalesce(content, '') || ' ' || coalesce(summary, '') || ' ' || coalesce(author_name, '') || ' ' || coalesce(author_handle, '')));
	`

	_, err = pool.Exec(ctx, indexQuery)
	if err != nil {
		return fmt.Errorf("failed to create search index: %w", err)
	}

	return nil
}

func ListThreads(ctx context.Context, pool *pgxpool.Pool) ([]models.Thread, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, x_id, author_name, author_handle, url, title, content, summary, category,
		       saved, status, likes_count, comments_count, views_count, created_at, updated_at
		FROM threads
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query threads: %w", err)
	}
	defer rows.Close()

	threads := make([]models.Thread, 0)
	for rows.Next() {
		var t models.Thread
		if err := rows.Scan(
			&t.ID,
			&t.XID,
			&t.AuthorName,
			&t.AuthorHandle,
			&t.URL,
			&t.Title,
			&t.Content,
			&t.Summary,
			&t.Category,
			&t.Saved,
			&t.Status,
			&t.LikesCount,
			&t.CommentsCount,
			&t.ViewsCount,
			&t.CreatedAt,
			&t.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan thread: %w", err)
		}
		threads = append(threads, t)
	}

	return threads, nil
}

func SearchThreads(ctx context.Context, pool *pgxpool.Pool, query string) ([]models.Thread, error) {
	searchTerm := "%" + query + "%"
	rows, err := pool.Query(ctx, `
		SELECT id, x_id, author_name, author_handle, url, title, content, summary, category,
		       saved, status, likes_count, comments_count, views_count, created_at, updated_at
		FROM threads
		WHERE title ILIKE $1
		   OR content ILIKE $1
		   OR summary ILIKE $1
		   OR author_name ILIKE $1
		   OR author_handle ILIKE $1
		ORDER BY created_at DESC
	`, searchTerm)
	if err != nil {
		return nil, fmt.Errorf("failed to search threads: %w", err)
	}
	defer rows.Close()

	threads := make([]models.Thread, 0)
	for rows.Next() {
		var t models.Thread
		if err := rows.Scan(
			&t.ID,
			&t.XID,
			&t.AuthorName,
			&t.AuthorHandle,
			&t.URL,
			&t.Title,
			&t.Content,
			&t.Summary,
			&t.Category,
			&t.Saved,
			&t.Status,
			&t.LikesCount,
			&t.CommentsCount,
			&t.ViewsCount,
			&t.CreatedAt,
			&t.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan search result: %w", err)
		}
		threads = append(threads, t)
	}

	return threads, nil
}

func CreateThread(ctx context.Context, pool *pgxpool.Pool, thread models.Thread) (models.Thread, error) {
	query := `
		INSERT INTO threads (x_id, author_name, author_handle, url, title, content, summary, category, saved, status, likes_count, comments_count, views_count)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, x_id, author_name, author_handle, url, title, content, summary, category, saved, status, likes_count, comments_count, views_count, created_at, updated_at
	`

	row := pool.QueryRow(ctx, query,
		thread.XID,
		thread.AuthorName,
		thread.AuthorHandle,
		thread.URL,
		thread.Title,
		thread.Content,
		thread.Summary,
		thread.Category,
		thread.Saved,
		thread.Status,
		thread.LikesCount,
		thread.CommentsCount,
		thread.ViewsCount,
	)

	var created models.Thread
	if err := row.Scan(
		&created.ID,
		&created.XID,
		&created.AuthorName,
		&created.AuthorHandle,
		&created.URL,
		&created.Title,
		&created.Content,
		&created.Summary,
		&created.Category,
		&created.Saved,
		&created.Status,
		&created.LikesCount,
		&created.CommentsCount,
		&created.ViewsCount,
		&created.CreatedAt,
		&created.UpdatedAt,
	); err != nil {
		return models.Thread{}, fmt.Errorf("failed to insert thread: %w", err)
	}

	return created, nil
}
