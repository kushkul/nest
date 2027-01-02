package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"nest-backend/internal/models"
)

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

const threadColumns = `
	id, CASE WHEN platform = 'x' THEN external_id ELSE '' END,
	coalesce(author_name, ''), coalesce(author_handle, ''), canonical_url, platform, kind,
	coalesce(title, ''), coalesce(content, ''), coalesce(summary, ''),
	tags, true, status, coalesce(likes_count, 0), coalesce(comments_count, 0),
	coalesce(views_count, 0), source_metadata->'public_metrics', source_metadata->'attachments',
	source_metadata->'thread_posts', coalesce(source_metadata->>'selected_post', ''),
	coalesce((source_metadata->>'thread_partial')::boolean, false),
	(SELECT jsonb_agg(jsonb_build_object('position', position, 'alt_text', alt_text) ORDER BY position)
	  FROM public.item_images WHERE item_id = items.id),
	published_at, saved_at, updated_at
`

func scanThread(row pgx.Row) (models.Thread, error) {
	var thread models.Thread
	err := row.Scan(
		&thread.ID, &thread.XID, &thread.AuthorName, &thread.AuthorHandle,
		&thread.URL, &thread.Platform, &thread.Kind, &thread.Title, &thread.Content, &thread.Summary,
		&thread.Tags, &thread.Saved, &thread.Status,
		&thread.LikesCount, &thread.CommentsCount, &thread.ViewsCount,
		&thread.PublicMetrics, &thread.Attachments, &thread.Posts, &thread.SelectedPost, &thread.ThreadPartial,
		&thread.Images, &thread.PublishedAt,
		&thread.CreatedAt, &thread.UpdatedAt,
	)
	return thread, err
}

func ListThreads(ctx context.Context, pool *pgxpool.Pool) ([]models.Thread, error) {
	return queryThreads(ctx, pool, `
		SELECT `+threadColumns+` FROM public.items
		WHERE deleted_at IS NULL
		ORDER BY saved_at DESC, id DESC
	`)
}

func SearchThreads(ctx context.Context, pool *pgxpool.Pool, query string) ([]models.Thread, error) {
	return queryThreads(ctx, pool, `
		SELECT `+threadColumns+` FROM public.items
		WHERE deleted_at IS NULL AND (
		       title ILIKE $1
		   OR content ILIKE $1
		   OR summary ILIKE $1
		   OR (source_metadata->'attachments')::text ILIKE $1
		   OR (source_metadata->'thread_posts')::text ILIKE $1
		   OR author_name ILIKE $1
		   OR author_handle ILIKE $1
		)
		ORDER BY saved_at DESC, id DESC
	`, "%"+query+"%")
}

func queryThreads(ctx context.Context, pool *pgxpool.Pool, query string, args ...any) ([]models.Thread, error) {
	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	threads := make([]models.Thread, 0)
	for rows.Next() {
		thread, err := scanThread(rows)
		if err != nil {
			return nil, err
		}
		threads = append(threads, thread)
	}
	return threads, rows.Err()
}

const xFetchPlaceholder = `(
	items.title IS NOT DISTINCT FROM 'Imported X thread'
	AND items.content IS NOT DISTINCT FROM 'Placeholder content pending real X API integration.'
)`

func DeleteThread(ctx context.Context, pool *pgxpool.Pool, id int64) (bool, error) {
	var exists bool
	err := pool.QueryRow(ctx, `
		WITH deleted AS (
			UPDATE public.items
			SET deleted_at = now(), updated_at = now()
			WHERE id = $1 AND deleted_at IS NULL
			RETURNING id
		)
		SELECT EXISTS (SELECT 1 FROM deleted)
		    OR EXISTS (SELECT 1 FROM public.items WHERE id = $1)
	`, id).Scan(&exists)
	return exists, err
}

func RestoreThread(ctx context.Context, pool *pgxpool.Pool, postID string, includeThread bool) (models.Thread, error) {
	// An active match takes priority over a deleted match for the same URL.
	row := pool.QueryRow(ctx, `
		WITH candidate AS (
			SELECT id FROM public.items
			WHERE platform = 'x' AND (
				(external_id = $1 AND deleted_at IS NOT NULL)
				OR (NOT $2 AND external_id = $1 AND NOT `+xFetchPlaceholder+`)
				OR ($2 AND source_metadata->'thread_post_ids' ? $1)
			)
			ORDER BY (deleted_at IS NULL) DESC, (external_id = $1) DESC, deleted_at DESC, id DESC
			LIMIT 1
		)
		UPDATE public.items
		SET deleted_at = NULL, saved_at = now(), updated_at = now()
		WHERE id = (SELECT id FROM candidate) AND deleted_at IS NOT NULL
		RETURNING `+threadColumns, postID, includeThread)
	return scanThread(row)
}

func HasFetchedXPost(ctx context.Context, pool *pgxpool.Pool, id string) (bool, error) {
	var saved bool
	err := pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM public.items
			WHERE deleted_at IS NULL AND platform = 'x' AND external_id = $1 AND NOT `+xFetchPlaceholder+`
		)
	`, id).Scan(&saved)
	return saved, err
}

func HasSavedXThread(ctx context.Context, pool *pgxpool.Pool, id string) (bool, error) {
	var saved bool
	err := pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM public.items
			WHERE deleted_at IS NULL AND platform = 'x' AND source_metadata->'thread_post_ids' ? $1
		)
	`, id).Scan(&saved)
	return saved, err
}

func CreateThread(ctx context.Context, pool *pgxpool.Pool, thread models.Thread, photos []models.ImageFile) (models.Thread, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return models.Thread{}, err
	}
	defer tx.Rollback(ctx)

	metadata := map[string]any{"public_metrics": thread.PublicMetrics, "attachments": thread.Attachments}
	if len(thread.Posts) > 0 {
		ids := make([]string, 0, len(thread.Posts))
		for _, member := range thread.Posts {
			ids = append(ids, member.ID)
		}
		metadata["thread_posts"] = thread.Posts
		metadata["thread_post_ids"] = ids
		metadata["selected_post"] = thread.SelectedPost
		metadata["thread_partial"] = thread.ThreadPartial
	}
	row := tx.QueryRow(ctx, `
		INSERT INTO public.items (
			platform, external_id, canonical_url, kind, author_name, author_handle,
			title, content, summary, tags, status, likes_count, comments_count, views_count,
			published_at, source_metadata
		)
		VALUES ('x', $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14,
		        $15::jsonb)
		ON CONFLICT (platform, external_id) DO UPDATE SET
			canonical_url = EXCLUDED.canonical_url,
			kind = EXCLUDED.kind,
			author_name = coalesce(nullif(EXCLUDED.author_name, ''), items.author_name),
			author_handle = coalesce(nullif(EXCLUDED.author_handle, ''), items.author_handle),
			title = EXCLUDED.title,
			content = EXCLUDED.content,
			summary = EXCLUDED.summary,
			tags = items.tags || ARRAY(
				SELECT incoming.tag
				FROM unnest(EXCLUDED.tags) WITH ORDINALITY AS incoming(tag, ord)
				WHERE NOT EXISTS (
					SELECT 1 FROM unnest(items.tags) AS existing(tag)
					WHERE lower(existing.tag) = lower(incoming.tag)
				)
				ORDER BY incoming.ord
			),
			likes_count = EXCLUDED.likes_count,
			comments_count = EXCLUDED.comments_count,
			views_count = EXCLUDED.views_count,
			published_at = EXCLUDED.published_at,
			source_metadata = items.source_metadata || CASE
				WHEN EXCLUDED.source_metadata ? 'thread_posts' AND items.source_metadata ? 'attachments'
					THEN EXCLUDED.source_metadata - 'attachments'
				ELSE EXCLUDED.source_metadata
			END,
			updated_at = now()
		WHERE items.deleted_at IS NULL AND (
		       `+xFetchPlaceholder+`
		   OR (EXCLUDED.source_metadata ? 'thread_posts' AND NOT (items.source_metadata ? 'thread_posts'))
		)
		RETURNING `+threadColumns,
		thread.XID, thread.URL, thread.Kind, thread.AuthorName, thread.AuthorHandle,
		thread.Title, thread.Content, thread.Summary, thread.Tags, thread.Status,
		thread.LikesCount, thread.CommentsCount, thread.ViewsCount,
		thread.PublishedAt, metadata,
	)
	created, err := scanThread(row)
	if err != nil {
		return models.Thread{}, err
	}
	for _, image := range photos {
		_, err := tx.Exec(ctx, `
			INSERT INTO public.item_images (item_id, position, media_key, alt_text, content_type, path)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, created.ID, image.Position, image.MediaKey, image.AltText, image.ContentType, image.Path)
		if err != nil {
			return models.Thread{}, err
		}
		created.Images = append(created.Images, image.ThreadImage)
	}
	if err := tx.Commit(ctx); err != nil {
		return models.Thread{}, err
	}
	return created, nil
}

func GetThreadImage(ctx context.Context, pool *pgxpool.Pool, id int64, position int) (models.ImageFile, error) {
	var image models.ImageFile
	err := pool.QueryRow(ctx, `
		SELECT image.content_type, image.path
		FROM public.item_images AS image
		JOIN public.items AS item ON item.id = image.item_id
		WHERE image.item_id = $1 AND image.position = $2 AND item.deleted_at IS NULL
	`, id, position).Scan(&image.ContentType, &image.Path)
	return image, err
}

func ThreadForLocalXImages(ctx context.Context, pool *pgxpool.Pool, postID string) (int64, error) {
	var id int64
	err := pool.QueryRow(ctx, `
		SELECT id FROM public.items
		WHERE platform = 'x' AND external_id = $1
		  AND deleted_at IS NULL
		  AND NOT EXISTS (SELECT 1 FROM public.item_images WHERE item_id = items.id)
	`, postID).Scan(&id)
	return id, err
}

func ImportLocalXImages(ctx context.Context, pool *pgxpool.Pool, id int64, images []models.ImageFile) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, image := range images {
		_, err := tx.Exec(ctx, `
			INSERT INTO public.item_images (item_id, position, media_key, content_type, path)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT DO NOTHING
		`, id, image.Position, image.MediaKey, image.ContentType, image.Path)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func ListTags(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	rows, err := pool.Query(ctx, `
		SELECT DISTINCT tag FROM public.items
		CROSS JOIN LATERAL unnest(tags) AS item_tag(tag)
		WHERE deleted_at IS NULL
		ORDER BY tag
	`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func UpdateThreadTags(ctx context.Context, pool *pgxpool.Pool, id int64, tags []string) (models.Thread, error) {
	row := pool.QueryRow(ctx, `
		UPDATE public.items
		SET tags = $2,
		    updated_at = CASE WHEN tags IS DISTINCT FROM $2 THEN now() ELSE updated_at END
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING `+threadColumns, id, tags)
	return scanThread(row)
}

func UpdateThreadStatus(ctx context.Context, pool *pgxpool.Pool, id int64, status string) (string, error) {
	var savedStatus string
	err := pool.QueryRow(ctx, `
		UPDATE public.items
		SET status = $2,
		    updated_at = CASE WHEN status IS DISTINCT FROM $2 THEN now() ELSE updated_at END
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING status
	`, id, status).Scan(&savedStatus)
	return savedStatus, err
}
