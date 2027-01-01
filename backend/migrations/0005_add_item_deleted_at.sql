ALTER TABLE public.items
    ADD COLUMN IF NOT EXISTS deleted_at timestamptz;
