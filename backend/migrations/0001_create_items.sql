BEGIN;

CREATE TABLE public.items (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    platform text NOT NULL CHECK (btrim(platform) <> ''),
    external_id text NOT NULL CHECK (btrim(external_id) <> ''),
    canonical_url text NOT NULL CHECK (btrim(canonical_url) <> ''),
    kind text NOT NULL CHECK (kind IN ('post', 'thread', 'discussion')),

    title text,
    summary text,
    content text,
    author_name text,
    author_handle text,
    published_at timestamptz,

    post_count integer CHECK (post_count > 0),
    likes_count bigint CHECK (likes_count >= 0),
    comments_count bigint CHECK (comments_count >= 0),
    views_count bigint CHECK (views_count >= 0),
    score bigint,

    source_metadata jsonb NOT NULL DEFAULT '{}'::jsonb
        CHECK (jsonb_typeof(source_metadata) = 'object'),

    status text NOT NULL DEFAULT 'yet_to_visit'
        CHECK (status IN ('yet_to_visit', 'working', 'done')),
    category text
        CHECK (category IN ('engineering', 'writing', 'career', 'personal')),

    saved_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT items_platform_external_id_key UNIQUE (platform, external_id)
);

DO $migration$
BEGIN
    IF to_regclass('public.threads') IS NULL THEN
        RETURN;
    END IF;

    LOCK TABLE public.threads IN SHARE MODE;

    IF EXISTS (SELECT 1 FROM public.threads WHERE NOT saved) THEN
        RAISE EXCEPTION 'Review unsaved legacy rows before migrating to a saved-item library';
    END IF;

    -- Constraints abort the migration if a URL cannot be resolved or two rows
    -- represent the same X post, so those cases can be reviewed explicitly.
    WITH legacy AS (
        SELECT threads.*,
               substring(
                   btrim(url) FROM
                   '(?i)^https?://(?:www\.|mobile\.)?(?:x\.com|twitter\.com)/(?:[a-z0-9_]+/|i/web/)status/([0-9]+)(?:[/?#]|$)'
               ) AS post_id
        FROM public.threads
    )
    INSERT INTO public.items (
        platform, external_id, canonical_url, kind,
        title, summary, content, author_name, author_handle,
        likes_count, comments_count, views_count,
        status, category, saved_at, updated_at
    )
    SELECT 'x', post_id, 'https://x.com/i/web/status/' || post_id, 'post',
           title, summary, content, author_name, author_handle,
           likes_count, comments_count, views_count,
           status, category, created_at, updated_at
    FROM legacy;
END;
$migration$;

CREATE INDEX items_status_saved_at_idx
    ON public.items (status, saved_at DESC, id DESC);

CREATE INDEX items_saved_at_idx
    ON public.items (saved_at DESC, id DESC);

COMMIT;
