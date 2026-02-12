-- pgwatch-copilot: Sample data bootstrap for demo purposes.
-- This script creates the pgwatch metrics database schema and populates it with realistic sample data.

-- ============================================================
-- 1. Create the metrics database if not exists
-- ============================================================

-- Run these as postgres superuser:
-- CREATE ROLE pgwatch WITH LOGIN PASSWORD 'pgwatchadmin';
-- CREATE DATABASE pgwatch_metrics OWNER pgwatch;
-- \c pgwatch_metrics

-- ============================================================
-- 2. Create admin schema (pgwatch measurement storage)
-- ============================================================

CREATE SCHEMA IF NOT EXISTS admin;

CREATE SCHEMA IF NOT EXISTS subpartitions;

CREATE EXTENSION IF NOT EXISTS btree_gin;

-- Storage type
CREATE TABLE IF NOT EXISTS admin.storage_schema_type (
    schema_type text NOT NULL DEFAULT 'postgres',
    initialized_on timestamptz NOT NULL DEFAULT now(),
    CHECK (
        schema_type IN ('postgres', 'timescale')
    )
);

DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM admin.storage_schema_type) THEN
    INSERT INTO admin.storage_schema_type DEFAULT VALUES;
  END IF;
END $$;

-- Metrics template
CREATE TABLE IF NOT EXISTS admin.metrics_template (
    time timestamptz NOT NULL DEFAULT now(),
    dbname text NOT NULL,
    data jsonb NOT NULL,
    tag_data jsonb,
    CHECK (false)
);

CREATE INDEX IF NOT EXISTS idx_metrics_template_dbname_time ON admin.metrics_template (dbname, time);

-- Distinct dbname/metrics lookup for Grafana
CREATE TABLE IF NOT EXISTS admin.all_distinct_dbname_metrics (
    dbname text NOT NULL,
    metric text NOT NULL,
    created_on timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (dbname, metric)
);

-- ============================================================
-- 3. Create metric tables (non-partitioned for simplicity)
-- ============================================================

-- db_stats
CREATE TABLE IF NOT EXISTS public.db_stats (
    time timestamptz NOT NULL DEFAULT now(),
    dbname text NOT NULL,
    data jsonb NOT NULL,
    tag_data jsonb
);

CREATE INDEX IF NOT EXISTS idx_db_stats_time ON public.db_stats (time DESC);

CREATE INDEX IF NOT EXISTS idx_db_stats_dbname ON public.db_stats (dbname, time DESC);

-- locks
CREATE TABLE IF NOT EXISTS public.locks (
    time timestamptz NOT NULL DEFAULT now(),
    dbname text NOT NULL,
    data jsonb NOT NULL,
    tag_data jsonb
);

CREATE INDEX IF NOT EXISTS idx_locks_time ON public.locks (time DESC);

CREATE INDEX IF NOT EXISTS idx_locks_dbname ON public.locks (dbname, time DESC);

-- stat_activity
CREATE TABLE IF NOT EXISTS public.stat_activity (
    time timestamptz NOT NULL DEFAULT now(),
    dbname text NOT NULL,
    data jsonb NOT NULL,
    tag_data jsonb
);

CREATE INDEX IF NOT EXISTS idx_stat_activity_time ON public.stat_activity (time DESC);

-- table_stats
CREATE TABLE IF NOT EXISTS public.table_stats (
    time timestamptz NOT NULL DEFAULT now(),
    dbname text NOT NULL,
    data jsonb NOT NULL,
    tag_data jsonb
);

CREATE INDEX IF NOT EXISTS idx_table_stats_time ON public.table_stats (time DESC);

-- index_stats
CREATE TABLE IF NOT EXISTS public.index_stats (
    time timestamptz NOT NULL DEFAULT now(),
    dbname text NOT NULL,
    data jsonb NOT NULL,
    tag_data jsonb
);

CREATE INDEX IF NOT EXISTS idx_index_stats_time ON public.index_stats (time DESC);

-- bgwriter
CREATE TABLE IF NOT EXISTS public.bgwriter (
    time timestamptz NOT NULL DEFAULT now(),
    dbname text NOT NULL,
    data jsonb NOT NULL,
    tag_data jsonb
);

CREATE INDEX IF NOT EXISTS idx_bgwriter_time ON public.bgwriter (time DESC);

-- wal
CREATE TABLE IF NOT EXISTS public.wal (
    time timestamptz NOT NULL DEFAULT now(),
    dbname text NOT NULL,
    data jsonb NOT NULL,
    tag_data jsonb
);

CREATE INDEX IF NOT EXISTS idx_wal_time ON public.wal (time DESC);

-- db_size
CREATE TABLE IF NOT EXISTS public.db_size (
    time timestamptz NOT NULL DEFAULT now(),
    dbname text NOT NULL,
    data jsonb NOT NULL,
    tag_data jsonb
);

CREATE INDEX IF NOT EXISTS idx_db_size_time ON public.db_size (time DESC);

-- backends
CREATE TABLE IF NOT EXISTS public.backends (
    time timestamptz NOT NULL DEFAULT now(),
    dbname text NOT NULL,
    data jsonb NOT NULL,
    tag_data jsonb
);

CREATE INDEX IF NOT EXISTS idx_backends_time ON public.backends (time DESC);

-- cpu_load
CREATE TABLE IF NOT EXISTS public.cpu_load (
    time timestamptz NOT NULL DEFAULT now(),
    dbname text NOT NULL,
    data jsonb NOT NULL,
    tag_data jsonb
);

CREATE INDEX IF NOT EXISTS idx_cpu_load_time ON public.cpu_load (time DESC);

-- replication
CREATE TABLE IF NOT EXISTS public.replication (
    time timestamptz NOT NULL DEFAULT now(),
    dbname text NOT NULL,
    data jsonb NOT NULL,
    tag_data jsonb
);

CREATE INDEX IF NOT EXISTS idx_replication_time ON public.replication (time DESC);

-- ============================================================
-- 4. Populate with realistic sample data
-- ============================================================

-- Generate data for the last 24 hours at 30-second intervals for two databases

-- db_stats — simulates a production database with growing transaction counts
INSERT INTO public.db_stats (time, dbname, data, tag_data)
SELECT
  ts,
  db,
  jsonb_build_object(
    'xact_commit', 1000000 + (extract(epoch from ts)::bigint % 50000) + (random() * 5000)::int,
    'xact_rollback', 50 + (random() * 30)::int,
    'deadlocks', CASE WHEN random() < 0.02 THEN (random() * 3)::int ELSE 0 END,
    'conflicts', 0,
    'temp_bytes', (random() * 50000000)::bigint,
    'blks_hit', 5000000 + (random() * 1000000)::bigint,
    'blks_read', 50000 + (random() * 20000)::bigint,
    'tup_returned', 3000000 + (random() * 500000)::bigint,
    'tup_fetched', 2000000 + (random() * 300000)::bigint,
    'tup_inserted', 10000 + (random() * 5000)::int,
    'tup_updated', 5000 + (random() * 3000)::int,
    'tup_deleted', 1000 + (random() * 500)::int,
    'postmaster_uptime_s', extract(epoch from (ts - (now() - interval '30 days')))::bigint,
    'numbackends', 15 + (random() * 30)::int
  ),
  jsonb_build_object('tag_host', 'prod-pg-01')
FROM
  generate_series(now() - interval '24 hours', now(), interval '30 seconds') AS ts,
  (VALUES ('production_app'), ('analytics_db')) AS dbs(db);

-- stat_activity — simulates session statistics
INSERT INTO public.stat_activity (time, dbname, data, tag_data)
SELECT
  ts,
  db,
  jsonb_build_object(
    'active', 5 + (random() * 20)::int,
    'idle', 10 + (random() * 15)::int,
    'idle_in_transaction', CASE WHEN random() < 0.1 THEN (random() * 8)::int ELSE (random() * 2)::int END,
    'waiting', CASE WHEN random() < 0.05 THEN (random() * 5)::int ELSE 0 END,
    'blocked_queries', CASE WHEN random() < 0.03 THEN (random() * 3)::int ELSE 0 END,
    'total', 20 + (random() * 40)::int,
    'max_connections', 200,
    'connections_used_pct', 10 + (random() * 25)::numeric(5,2)
  ),
  jsonb_build_object('tag_host', 'prod-pg-01')
FROM
  generate_series(now() - interval '24 hours', now(), interval '30 seconds') AS ts,
  (VALUES ('production_app'), ('analytics_db')) AS dbs(db);

-- locks — simulates lock activity with occasional spikes
INSERT INTO public.locks (time, dbname, data, tag_data)
SELECT
  ts,
  db,
  jsonb_build_object(
    'access_share', 10 + (random() * 20)::int,
    'row_share', (random() * 5)::int,
    'row_exclusive', 2 + (random() * 10)::int,
    'share_update_exclusive', (random() * 3)::int,
    'share', (random() * 2)::int,
    'share_row_exclusive', 0,
    'exclusive', CASE WHEN random() < 0.05 THEN (random() * 3)::int ELSE 0 END,
    'access_exclusive', CASE WHEN random() < 0.02 THEN 1 ELSE 0 END,
    'deadlocks', CASE WHEN random() < 0.01 THEN 1 ELSE 0 END
  ),
  jsonb_build_object('tag_host', 'prod-pg-01')
FROM
  generate_series(now() - interval '24 hours', now(), interval '60 seconds') AS ts,
  (VALUES ('production_app'), ('analytics_db')) AS dbs(db);

-- table_stats — simulates table-level statistics
INSERT INTO public.table_stats (time, dbname, data, tag_data)
SELECT
  ts,
  db,
  jsonb_build_object(
    'seq_scan', 500 + (random() * 1000)::bigint,
    'idx_scan', 50000 + (random() * 100000)::bigint,
    'n_live_tup', 1000000 + (random() * 500000)::bigint,
    'n_dead_tup', CASE WHEN random() < 0.1 THEN (15000 + random() * 30000)::bigint ELSE (500 + random() * 2000)::bigint END,
    'heap_blks_read', 10000 + (random() * 5000)::bigint,
    'heap_blks_hit', 500000 + (random() * 200000)::bigint,
    'last_vacuum', (ts - interval '2 hours')::text,
    'last_autovacuum', (ts - interval '1 hour')::text
  ),
  jsonb_build_object('tag_table', 'orders', 'tag_schema', 'public', 'tag_host', 'prod-pg-01')
FROM
  generate_series(now() - interval '24 hours', now(), interval '5 minutes') AS ts,
  (VALUES ('production_app'), ('analytics_db')) AS dbs(db);

-- bgwriter — simulates background writer statistics
INSERT INTO public.bgwriter (time, dbname, data, tag_data)
SELECT
  ts,
  'production_app',
  jsonb_build_object(
    'checkpoints_timed', 100 + (extract(epoch from ts)::bigint % 500),
    'checkpoints_req', 5 + (random() * 10)::int,
    'buffers_checkpoint', 50000 + (random() * 30000)::bigint,
    'buffers_clean', 10000 + (random() * 5000)::bigint,
    'buffers_backend', 20000 + (random() * 15000)::bigint,
    'maxwritten_clean', (random() * 5)::int,
    'buffers_alloc', 100000 + (random() * 50000)::bigint
  ),
  jsonb_build_object('tag_host', 'prod-pg-01')
FROM
  generate_series(now() - interval '24 hours', now(), interval '60 seconds') AS ts;

-- wal — simulates WAL statistics
INSERT INTO public.wal (time, dbname, data, tag_data)
SELECT
  ts,
  'production_app',
  jsonb_build_object(
    'wal_records', 100000 + (random() * 50000)::bigint,
    'wal_bytes', 50000000 + (random() * 30000000)::bigint,
    'wal_buffers_full', (random() * 10)::int,
    'wal_write', 5000 + (random() * 3000)::bigint,
    'wal_sync', 5000 + (random() * 3000)::bigint
  ),
  jsonb_build_object('tag_host', 'prod-pg-01')
FROM
  generate_series(now() - interval '24 hours', now(), interval '60 seconds') AS ts;

-- db_size — simulates database size growth
INSERT INTO public.db_size (time, dbname, data, tag_data)
SELECT
  ts,
  db,
  jsonb_build_object(
    'size_b', CASE
      WHEN db = 'production_app' THEN 5368709120 + (extract(epoch from (ts - (now() - interval '24 hours'))) * 1000)::bigint
      ELSE 2147483648 + (extract(epoch from (ts - (now() - interval '24 hours'))) * 500)::bigint
    END,
    'size_mb', CASE
      WHEN db = 'production_app' THEN 5120 + (extract(epoch from (ts - (now() - interval '24 hours'))) / 1000)::int
      ELSE 2048 + (extract(epoch from (ts - (now() - interval '24 hours'))) / 2000)::int
    END
  ),
  jsonb_build_object('tag_host', 'prod-pg-01')
FROM
  generate_series(now() - interval '24 hours', now(), interval '5 minutes') AS ts,
  (VALUES ('production_app'), ('analytics_db')) AS dbs(db);

-- backends — simulates connection backend info
INSERT INTO public.backends (time, dbname, data, tag_data)
SELECT
  ts,
  db,
  jsonb_build_object(
    'numbackends', 15 + (random() * 35)::int,
    'max_connections', 200,
    'pct_used', (15 + (random() * 35)) / 2.0
  ),
  jsonb_build_object('tag_host', 'prod-pg-01')
FROM
  generate_series(now() - interval '24 hours', now(), interval '60 seconds') AS ts,
  (VALUES ('production_app'), ('analytics_db')) AS dbs(db);

-- cpu_load — simulates CPU load metrics
INSERT INTO public.cpu_load (time, dbname, data, tag_data)
SELECT
  ts,
  'production_app',
  jsonb_build_object(
    'load_1min', 0.5 + (random() * 3)::numeric(5,2),
    'load_5min', 0.8 + (random() * 2.5)::numeric(5,2),
    'load_15min', 1.0 + (random() * 2)::numeric(5,2)
  ),
  jsonb_build_object('tag_host', 'prod-pg-01')
FROM
  generate_series(now() - interval '24 hours', now(), interval '60 seconds') AS ts;

-- replication — simulates replication lag data
INSERT INTO public.replication (time, dbname, data, tag_data)
SELECT
  ts,
  'production_app',
  jsonb_build_object(
    'in_recovery', 0,
    'replay_lag_b', (random() * 1048576)::bigint,
    'replay_lag_s', (random() * 5)::numeric(5,2),
    'write_lag_s', (random() * 2)::numeric(5,2),
    'flush_lag_s', (random() * 3)::numeric(5,2)
  ),
  jsonb_build_object('tag_host', 'prod-pg-01', 'tag_replica', 'replica-01')
FROM
  generate_series(now() - interval '24 hours', now(), interval '60 seconds') AS ts;

-- ============================================================
-- 5. Populate the lookup table
-- ============================================================

INSERT INTO
    admin.all_distinct_dbname_metrics (dbname, metric)
VALUES ('production_app', 'db_stats'),
    (
        'production_app',
        'stat_activity'
    ),
    ('production_app', 'locks'),
    (
        'production_app',
        'table_stats'
    ),
    (
        'production_app',
        'index_stats'
    ),
    ('production_app', 'bgwriter'),
    ('production_app', 'wal'),
    ('production_app', 'db_size'),
    ('production_app', 'backends'),
    ('production_app', 'cpu_load'),
    (
        'production_app',
        'replication'
    ),
    ('analytics_db', 'db_stats'),
    (
        'analytics_db',
        'stat_activity'
    ),
    ('analytics_db', 'locks'),
    ('analytics_db', 'table_stats'),
    ('analytics_db', 'db_size'),
    ('analytics_db', 'backends') ON CONFLICT DO NOTHING;

-- ============================================================
-- Done! The metrics database is ready for pgwatch-copilot
-- ============================================================
SELECT
    'Sample data loaded successfully!' AS status,
    (
        SELECT count(*)
        FROM public.db_stats
    ) AS db_stats_rows,
    (
        SELECT count(*)
        FROM public.locks
    ) AS lock_rows,
    (
        SELECT count(*)
        FROM public.stat_activity
    ) AS stat_activity_rows,
    (
        SELECT count(*)
        FROM public.table_stats
    ) AS table_stats_rows;