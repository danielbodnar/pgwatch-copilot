-- Shift all metric table timestamps so the latest row is at now()
DO $$
DECLARE
    tbl text;
BEGIN
    FOR tbl IN
        SELECT tablename FROM pg_tables
        WHERE schemaname = 'public'
          AND tablename NOT LIKE 'pg_%'
          AND tablename NOT LIKE 'sql_%'
    LOOP
        EXECUTE format(
            'UPDATE public.%I SET time = time + (now() - (SELECT MAX(time) FROM public.%I))',
            tbl, tbl
        );
        RAISE NOTICE 'Shifted timestamps for: %', tbl;
    END LOOP;
END $$;