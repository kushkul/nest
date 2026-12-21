DO $migration$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'items' AND column_name = 'category'
    ) THEN
        RETURN;
    END IF;

    LOCK TABLE public.items IN ACCESS EXCLUSIVE MODE;

    UPDATE public.items AS item
    SET tags = array_prepend(item.category, item.tags)
    WHERE item.category IS NOT NULL
      AND NOT EXISTS (
          SELECT 1 FROM unnest(item.tags) AS tag(value)
          WHERE lower(btrim(tag.value)) = lower(item.category)
      );

    ALTER TABLE public.items DROP COLUMN category;
END;
$migration$;
