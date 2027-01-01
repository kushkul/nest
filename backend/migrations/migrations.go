package migrations

import (
	"context"
	_ "embed"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed 0001_create_items.sql
var createItems string

//go:embed 0002_add_item_tags.sql
var addItemTags string

//go:embed 0003_merge_item_categories_into_tags.sql
var mergeItemCategoriesIntoTags string

//go:embed 0004_create_item_images.sql
var createItemImages string

//go:embed 0005_add_item_deleted_at.sql
var addItemDeletedAt string

func Apply(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Serialize startup migrations across server instances.
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(846173802)"); err != nil {
		return err
	}

	var itemsExist bool
	if err := tx.QueryRow(ctx, "SELECT to_regclass('public.items') IS NOT NULL").Scan(&itemsExist); err != nil {
		return err
	}
	if !itemsExist {
		// The SQL file also runs standalone, where it needs its own transaction.
		query := strings.TrimPrefix(strings.TrimSpace(createItems), "BEGIN;")
		query = strings.TrimSuffix(query, "COMMIT;")
		if _, err := tx.Exec(ctx, query); err != nil {
			return fmt.Errorf("create items: %w", err)
		}
	}

	var tagsExist bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns
			WHERE table_schema = 'public' AND table_name = 'items' AND column_name = 'tags'
		)
	`).Scan(&tagsExist); err != nil {
		return err
	}
	if !tagsExist {
		if _, err := tx.Exec(ctx, addItemTags); err != nil {
			return fmt.Errorf("add item tags: %w", err)
		}
	}

	if _, err := tx.Exec(ctx, mergeItemCategoriesIntoTags); err != nil {
		return fmt.Errorf("merge item categories into tags: %w", err)
	}
	if _, err := tx.Exec(ctx, createItemImages); err != nil {
		return fmt.Errorf("create item images: %w", err)
	}
	if _, err := tx.Exec(ctx, addItemDeletedAt); err != nil {
		return fmt.Errorf("add item deleted timestamp: %w", err)
	}

	return tx.Commit(ctx)
}
