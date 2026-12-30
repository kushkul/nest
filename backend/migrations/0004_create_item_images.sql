CREATE TABLE IF NOT EXISTS public.item_images (
    item_id bigint NOT NULL REFERENCES public.items(id) ON DELETE CASCADE,
    position integer NOT NULL CHECK (position BETWEEN 1 AND 3),
    media_key text NOT NULL,
    alt_text text NOT NULL DEFAULT '',
    content_type text NOT NULL CHECK (content_type IN ('image/jpeg', 'image/png', 'image/webp')),
    path text NOT NULL CHECK (path ~ '^x/[0-9]{1,19}/3_[0-9]+\.(jpg|png|webp)$'),
    PRIMARY KEY (item_id, position),
    UNIQUE (item_id, media_key)
);
