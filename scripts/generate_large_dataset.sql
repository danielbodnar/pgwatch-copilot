-- ============================================================================
-- pgwatch-copilot: Production-Scale Test Data Generator
-- ============================================================================
-- This script generates 7 days of realistic PostgreSQL monitoring metrics
-- at 30-second intervals across 5 databases, producing ~1M+ rows total.
-- Run this AFTER the initial sample_data.sql has been loaded.
--
-- Usage:
--   psql -U pgwatch -d pgwatch_metrics -f scripts/generate_large_dataset.sql
-- ============================================================================

-- Add more monitored databases to simulate a production fleet
INSERT INTO
    admin.all_distinct_dbname_metrics (dbname, metric)
VALUES ('ecommerce_prod', 'db_stats'),
    ('ecommerce_prod', 'locks'),
    (
        'ecommerce_prod',
        'stat_activity'
    ),
    ('payment_service', 'db_stats'),
    ('payment_service', 'locks'),
    (
        'payment_service',
        'stat_activity'
    ),
    ('user_auth_db', 'db_stats'),
    ('user_auth_db', 'locks'),
    (
        'user_auth_db',
        'stat_activity'
    ) ON CONFLICT DO NOTHING;

-- ── db_stats: 7 days × 5 databases × every 30s ≈ 100k rows ────────────────
INSERT INTO public.db_stats (time, dbname, data, tag_data)
SELECT
  ts,
  db,
  jsonb_build_object(
    'xact_commit',     (800000 + (random() * 400000)::int),
    'xact_rollback',   (100 + (random() * 500)::int),
    'deadlocks',       CASE WHEN random() < 0.02 THEN (1 + (random()*3)::int) ELSE 0 END,
    'conflicts',       CASE WHEN random() < 0.01 THEN (1 + (random()*2)::int) ELSE 0 END,
    'temp_bytes',      (random() * 100000000)::bigint,
    'blks_hit',        (4000000 + (random() * 2000000)::int),
    'blks_read',       (40000 + (random() * 30000)::int),
    'tup_returned',    (1500000 + (random() * 1000000)::int),
    'tup_fetched',     (1200000 + (random() * 800000)::int),
    'tup_inserted',    (50000 + (random() * 50000)::int),
    'tup_updated',     (3000 + (random() * 5000)::int),
    'tup_deleted',     (1000 + (random() * 3000)::int),
    'postmaster_uptime_s', extract(epoch from (ts - (now() - interval '30 days')))::int
  ),
  '{}'::jsonb
FROM
  generate_series(now() - interval '7 days', now(), interval '30 seconds') AS ts
  CROSS JOIN (VALUES ('production_app'),('analytics_db'),('ecommerce_prod'),('payment_service'),('user_auth_db')) AS dbs(db);

-- ── stat_activity: simulate varying session loads ──────────────────────────
INSERT INTO public.stat_activity (time, dbname, data, tag_data)
SELECT
  ts,
  db,
  jsonb_build_object(
    'active',              CASE
                             WHEN db = 'ecommerce_prod' THEN (15 + (random()*40)::int)
                             WHEN db = 'payment_service' THEN (5 + (random()*15)::int)
                             ELSE (3 + (random()*20)::int)
                           END,
    'idle',                (10 + (random() * 30)::int),
    'idle_in_transaction', CASE WHEN random() < 0.1 THEN (3 + (random()*8)::int) ELSE (random()*2)::int END,
    'waiting',             CASE WHEN random() < 0.05 THEN (1 + (random()*5)::int) ELSE 0 END,
    'blocked_queries',     CASE WHEN random() < 0.03 THEN (1 + (random()*3)::int) ELSE 0 END
  ),
  '{}'::jsonb
FROM
  generate_series(now() - interval '7 days', now(), interval '30 seconds') AS ts
  CROSS JOIN (VALUES ('production_app'),('analytics_db'),('ecommerce_prod'),('payment_service'),('user_auth_db')) AS dbs(db);

-- ── locks: simulate realistic lock patterns ────────────────────────────────
INSERT INTO public.locks (time, dbname, data, tag_data)
SELECT
  ts,
  db,
  jsonb_build_object(
    'access_share',      (5 + (random() * 20)::int),
    'row_share',         (2 + (random() * 10)::int),
    'row_exclusive',     (3 + (random() * 15)::int),
    'share',             (random() * 3)::int,
    'share_row_exclusive', (random() * 2)::int,
    'exclusive',         CASE WHEN random() < 0.05 THEN (1 + (random()*3)::int) ELSE 0 END,
    'access_exclusive',  CASE WHEN random() < 0.02 THEN 1 ELSE 0 END,
    'deadlocks',         CASE WHEN random() < 0.005 THEN 1 ELSE 0 END
  ),
  '{}'::jsonb
FROM
  generate_series(now() - interval '7 days', now(), interval '30 seconds') AS ts
  CROSS JOIN (VALUES ('production_app'),('analytics_db'),('ecommerce_prod'),('payment_service'),('user_auth_db')) AS dbs(db);

-- ── table_stats: simulate table growth and vacuum activity ─────────────────
INSERT INTO public.table_stats (time, dbname, data, tag_data)
SELECT
  ts,
  db,
  jsonb_build_object(
    'seq_scan',      (1000 + (random() * 5000)::int),
    'idx_scan',      (50000 + (random() * 200000)::int),
    'n_live_tup',    (500000 + (random() * 2000000)::int),
    'n_dead_tup',    CASE
                       WHEN random() < 0.1 THEN (20000 + (random()*50000)::int)
                       ELSE (100 + (random()*5000)::int)
                     END,
    'last_vacuum',   ts - ((random() * 86400)::int || ' seconds')::interval,
    'last_autovacuum', ts - ((random() * 43200)::int || ' seconds')::interval
  ),
  '{}'::jsonb
FROM
  generate_series(now() - interval '7 days', now(), interval '60 seconds') AS ts
  CROSS JOIN (VALUES ('production_app'),('analytics_db'),('ecommerce_prod'),('payment_service'),('user_auth_db')) AS dbs(db);

-- ── bgwriter: checkpoint and buffer stats ──────────────────────────────────
INSERT INTO public.bgwriter (time, dbname, data, tag_data)
SELECT
  ts,
  'cluster',
  jsonb_build_object(
    'checkpoints_timed',  (500 + (random() * 200)::int),
    'checkpoints_req',    (5 + (random() * 20)::int),
    'buffers_checkpoint',  (100000 + (random() * 50000)::int),
    'buffers_clean',       (5000 + (random() * 3000)::int),
    'buffers_backend',     (2000 + (random() * 5000)::int),
    'buffers_alloc',       (500000 + (random() * 200000)::int)
  ),
  '{}'::jsonb
FROM
  generate_series(now() - interval '7 days', now(), interval '60 seconds') AS ts;

-- ── db_size: track database growth ─────────────────────────────────────────
INSERT INTO public.db_size (time, dbname, data, tag_data)
SELECT
  ts,
  db,
  jsonb_build_object(
    'size_b', CASE
      WHEN db = 'ecommerce_prod'  THEN 50000000000 + (extract(epoch from ts - (now()-interval '7 days')) * 10000)::bigint
      WHEN db = 'production_app'  THEN 30000000000 + (extract(epoch from ts - (now()-interval '7 days')) * 8000)::bigint
      WHEN db = 'analytics_db'    THEN 80000000000 + (extract(epoch from ts - (now()-interval '7 days')) * 15000)::bigint
      WHEN db = 'payment_service' THEN 10000000000 + (extract(epoch from ts - (now()-interval '7 days')) * 3000)::bigint
      ELSE 5000000000 + (extract(epoch from ts - (now()-interval '7 days')) * 2000)::bigint
    END
  ),
  '{}'::jsonb
FROM
  generate_series(now() - interval '7 days', now(), interval '5 minutes') AS ts
  CROSS JOIN (VALUES ('production_app'),('analytics_db'),('ecommerce_prod'),('payment_service'),('user_auth_db')) AS dbs(db);

-- ── cpu_load: simulate varying CPU patterns ────────────────────────────────
INSERT INTO public.cpu_load (time, dbname, data, tag_data)
SELECT
  ts,
  db,
  jsonb_build_object(
    'load_1m',  CASE
                  WHEN db = 'ecommerce_prod' THEN 2.5 + random() * 4
                  WHEN db = 'analytics_db' THEN 4.0 + random() * 6
                  ELSE 0.5 + random() * 3
                END,
    'load_5m',  1.0 + random() * 3,
    'load_15m', 0.8 + random() * 2
  ),
  '{}'::jsonb
FROM
  generate_series(now() - interval '7 days', now(), interval '30 seconds') AS ts
  CROSS JOIN (VALUES ('production_app'),('analytics_db'),('ecommerce_prod'),('payment_service'),('user_auth_db')) AS dbs(db);

-- Print summary
DO $$
DECLARE
  t record;
  total bigint := 0;
BEGIN
  RAISE NOTICE '══════════════════════════════════════════════════';
  RAISE NOTICE '  pgwatch-copilot: Large Dataset Generation Complete';
  RAISE NOTICE '══════════════════════════════════════════════════';
  FOR t IN
    SELECT relname, n_live_tup
    FROM pg_stat_user_tables
    WHERE schemaname = 'public'
    ORDER BY relname
  LOOP
    RAISE NOTICE '  %-20s  %s rows', t.relname, to_char(t.n_live_tup, '999,999,999');
    total := total + t.n_live_tup;
  END LOOP;
  RAISE NOTICE '──────────────────────────────────────────────────';
  RAISE NOTICE '  TOTAL                 %s rows', to_char(total, '999,999,999');
  RAISE NOTICE '══════════════════════════════════════════════════';
END $$;

-- Force pg_stat_user_tables update
ANALYZE;