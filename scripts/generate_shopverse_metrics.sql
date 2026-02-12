-- ============================================================================
--  PGWATCH METRICS  –  Realistic monitoring data for "shopverse"
--  Generates 7 days of metrics that reflect the actual shopverse DB patterns
-- ============================================================================
\c pgwatch_metrics

-- ── Clean old data ──────────────────────────────────────────────────────────
TRUNCATE db_stats,
stat_activity,
locks,
table_stats,
index_stats,
wal,
bgwriter,
cpu_load,
db_size,
replication,
backends CASCADE;

-- Delete from admin table
DELETE FROM admin.all_distinct_dbname_metrics;

-- Register the single database
INSERT INTO admin.all_distinct_dbname_metrics (dbname, metric)
SELECT 'shopverse', m
FROM unnest(ARRAY[
    'db_stats','stat_activity','locks','table_stats','index_stats',
    'wal','bgwriter','cpu_load','db_size','backends'
]) AS m;

-- ============================================================================
--  HELPER: Generate timestamps (every 5 min for 7 days = 2016 points)
-- ============================================================================

-- ── db_stats  (transaction patterns — busy during business hours) ───────────
INSERT INTO db_stats (time, dbname, data, tag_data)
SELECT
    ts,
    'shopverse',
    jsonb_build_object(
        -- Commits spike during 9am-9pm, low at night
        'xact_commit',    ROUND((
            CASE
                WHEN EXTRACT(hour FROM ts) BETWEEN 9 AND 21
                THEN 3000 + (random() * 2000) + (CASE WHEN EXTRACT(dow FROM ts) IN (0,6) THEN 500 ELSE 0 END)
                ELSE 200 + (random() * 300)
            END
        )::numeric),
        'xact_rollback',  ROUND((
            CASE
                WHEN EXTRACT(hour FROM ts) BETWEEN 9 AND 21
                THEN 15 + (random() * 35)    -- 0.5-1% rollback rate during peak
                ELSE 2 + (random() * 5)
            END
        )::numeric),
        'deadlocks',      CASE
                            WHEN random() < 0.03 THEN FLOOR(1 + random() * 3)  -- 3% chance of deadlocks
                            ELSE 0
                          END,
        'conflicts',      CASE WHEN random() < 0.01 THEN 1 ELSE 0 END,
        'temp_bytes',     ROUND((random() * 50000000)::numeric),  -- up to 50MB temp
        'blks_hit',       ROUND((
            50000 + (random() * 150000) +
            CASE WHEN EXTRACT(hour FROM ts) BETWEEN 9 AND 21 THEN 100000 ELSE 0 END
        )::numeric),
        'blks_read',      ROUND((
            500 + (random() * 2000) +
            CASE WHEN EXTRACT(hour FROM ts) BETWEEN 6 AND 8 THEN 5000 ELSE 0 END  -- cache cold in morning
        )::numeric),
        'tup_returned',   ROUND((10000 + random() * 90000)::numeric),
        'tup_fetched',    ROUND((8000 + random() * 70000)::numeric),
        'tup_inserted',   ROUND((
            CASE WHEN EXTRACT(hour FROM ts) BETWEEN 9 AND 21 THEN 500 + random() * 2000 ELSE 50 + random() * 100 END
        )::numeric),
        'tup_updated',    ROUND((
            CASE WHEN EXTRACT(hour FROM ts) BETWEEN 9 AND 21 THEN 300 + random() * 1500 ELSE 20 + random() * 50 END
        )::numeric),
        'tup_deleted',    ROUND((
            CASE WHEN EXTRACT(hour FROM ts) = 3 THEN 1000 + random() * 5000  -- nightly cleanup jobs at 3am
            ELSE 10 + random() * 100 END
        )::numeric),
        -- Cache hit ratio: good during day (97-99%), worse in early morning (92-96%)
        'cache_hit_ratio', ROUND((
            CASE
                WHEN EXTRACT(hour FROM ts) BETWEEN 6 AND 8 THEN 92 + random() * 4
                ELSE 97 + random() * 2.5
            END
        )::numeric, 2)
    ),
    jsonb_build_object('server', 'prod-db-01', 'cluster', 'primary')
FROM generate_series(
    now() - interval '7 days',
    now(),
    interval '5 minutes'
) AS ts;

-- ── stat_activity (sessions — correlate with business hours) ────────────────
INSERT INTO
    stat_activity (time, dbname, data, tag_data)
SELECT
    ts,
    'shopverse',
    jsonb_build_object (
        'active',
        CASE
            WHEN EXTRACT(
                hour
                FROM ts
            ) BETWEEN 10 AND 20  THEN 15 + FLOOR(random () * 25)
            WHEN EXTRACT(
                hour
                FROM ts
            ) BETWEEN 8 AND 22  THEN 5 + FLOOR(random () * 10)
            ELSE 1 + FLOOR(random () * 3)
        END,
        'idle',
        CASE
            WHEN EXTRACT(
                hour
                FROM ts
            ) BETWEEN 9 AND 21  THEN 30 + FLOOR(random () * 20)
            ELSE 5 + FLOOR(random () * 5)
        END,
        'idle_in_transaction',
        CASE
            WHEN EXTRACT(
                hour
                FROM ts
            ) BETWEEN 12 AND 14  THEN 3 + FLOOR(random () * 5) -- lunch rush
            WHEN EXTRACT(
                hour
                FROM ts
            ) BETWEEN 17 AND 19  THEN 2 + FLOOR(random () * 4) -- evening rush
            WHEN random () < 0.05 THEN 1 -- occasional leak
            ELSE 0
        END,
        'waiting',
        CASE
            WHEN random () < 0.08 THEN FLOOR(1 + random () * 3)
            ELSE 0
        END,
        'blocked_queries',
        CASE
            WHEN random () < 0.04 THEN FLOOR(1 + random () * 2)
            ELSE 0
        END,
        'max_tx_age_seconds',
        CASE
            WHEN random () < 0.02 THEN FLOOR(300 + random () * 600) -- 5-15min old tx (bad!)
            WHEN random () < 0.1 THEN FLOOR(30 + random () * 60)
            ELSE FLOOR(random () * 10)
        END,
        'total_connections',
        CASE
            WHEN EXTRACT(
                hour
                FROM ts
            ) BETWEEN 10 AND 20  THEN 50 + FLOOR(random () * 30)
            ELSE 10 + FLOOR(random () * 10)
        END
    ),
    jsonb_build_object ('server', 'prod-db-01')
FROM generate_series (
        now() - interval '7 days', now(), interval '5 minutes'
    ) AS ts;

-- ── locks (correlated with order processing) ────────────────────────────────
INSERT INTO locks (time, dbname, data, tag_data)
SELECT
    ts,
    'shopverse',
    jsonb_build_object(
        'access_share',         FLOOR(20 + random() * 40),   -- SELECTs (always present)
        'row_share',            FLOOR(5 + random() * 15),    -- FOR UPDATE (inventory checks)
        'row_exclusive',        CASE                         -- INSERT/UPDATE (orders, cart)
                                    WHEN EXTRACT(hour FROM ts) BETWEEN 9 AND 21 THEN FLOOR(10 + random() * 25)
                                    ELSE FLOOR(2 + random() * 5)
                                END,
        'share',                CASE WHEN random() < 0.1 THEN FLOOR(1 + random() * 3) ELSE 0 END,
        'share_row_exclusive',  CASE WHEN random() < 0.05 THEN 1 ELSE 0 END,
        'exclusive',            CASE
                                    WHEN EXTRACT(hour FROM ts) = 3 THEN FLOOR(1 + random() * 3)  -- nightly maintenance
                                    WHEN random() < 0.03 THEN 1
                                    ELSE 0
                                END,
        'access_exclusive',     CASE
                                    WHEN EXTRACT(hour FROM ts) = 3 AND random() < 0.2 THEN 1  -- DDL during maintenance
                                    ELSE 0
                                END,
        'deadlock_count',       CASE
                                    WHEN EXTRACT(hour FROM ts) BETWEEN 11 AND 13 AND random() < 0.05 THEN 1  -- lunch rush deadlocks
                                    WHEN EXTRACT(hour FROM ts) BETWEEN 17 AND 19 AND random() < 0.04 THEN 1  -- evening rush
                                    ELSE 0
                                END,
        -- Which tables are most locked
        'most_locked_table',    (ARRAY['orders','cart_items','inventory','payments','order_items'])[1 + (EXTRACT(epoch FROM ts)::int % 5)]
    ),
    jsonb_build_object('server', 'prod-db-01')
FROM generate_series(now() - interval '7 days', now(), interval '5 minutes') AS ts;

-- ── table_stats (per-table metrics — realistic bloat patterns) ──────────────
-- We generate stats for the key tables with different characteristics

-- orders: moderate writes, some dead tuples from status updates
INSERT INTO table_stats (time, dbname, data, tag_data)
SELECT ts, 'shopverse',
    jsonb_build_object(
        'table_name', 'orders',
        'seq_scan', FLOOR(50 + random() * 100),
        'idx_scan', FLOOR(2000 + random() * 5000),
        'n_live_tup', 25000 + FLOOR(random() * 200),
        'n_dead_tup', CASE
            WHEN EXTRACT(hour FROM ts) BETWEEN 9 AND 21 THEN 800 + FLOOR(random() * 500)  -- bloat during business
            WHEN EXTRACT(hour FROM ts) = 3 THEN FLOOR(random() * 50)  -- clean after vacuum
            ELSE 200 + FLOOR(random() * 300)
        END,
        'last_vacuum', (ts - interval '2 hours')::text,
        'last_autovacuum', (ts - interval '45 minutes')::text,
        'n_tup_ins', FLOOR(100 + random() * 400),
        'n_tup_upd', FLOOR(200 + random() * 800),  -- lots of status updates
        'n_tup_del', FLOOR(5 + random() * 20),
        'table_size_bytes', 52428800 + FLOOR(random() * 5242880)  -- ~50-55 MB
    ),
    jsonb_build_object('schema', 'public')
FROM generate_series(now() - interval '7 days', now(), interval '5 minutes') AS ts;

-- cart_items: high churn, lots of dead tuples (the "problem" table)
INSERT INTO table_stats (time, dbname, data, tag_data)
SELECT ts, 'shopverse',
    jsonb_build_object(
        'table_name', 'cart_items',
        'seq_scan', FLOOR(200 + random() * 500),   -- many seq scans (needs index?)
        'idx_scan', FLOOR(100 + random() * 300),
        'n_live_tup', 1500 + FLOOR(random() * 500),
        'n_dead_tup', CASE
            WHEN EXTRACT(hour FROM ts) BETWEEN 9 AND 21 THEN 3000 + FLOOR(random() * 2000)  -- heavy bloat!
            WHEN EXTRACT(hour FROM ts) = 3 THEN 100 + FLOOR(random() * 200)
            ELSE 1500 + FLOOR(random() * 1000)
        END,
        'last_vacuum', (ts - interval '6 hours')::text,       -- vacuum not running often enough
        'last_autovacuum', (ts - interval '3 hours')::text,
        'n_tup_ins', FLOOR(500 + random() * 1500),
        'n_tup_upd', FLOOR(300 + random() * 800),
        'n_tup_del', FLOOR(400 + random() * 1200),            -- high delete rate
        'table_size_bytes', 8388608 + FLOOR(random() * 4194304)  -- 8-12 MB (bloated for row count)
    ),
    jsonb_build_object('schema', 'public')
FROM generate_series(now() - interval '7 days', now(), interval '5 minutes') AS ts;

-- user_sessions: very high churn, dead tuple monster
INSERT INTO table_stats (time, dbname, data, tag_data)
SELECT ts, 'shopverse',
    jsonb_build_object(
        'table_name', 'user_sessions',
        'seq_scan', FLOOR(10 + random() * 30),
        'idx_scan', FLOOR(5000 + random() * 10000),
        'n_live_tup', 15000 + FLOOR(random() * 5000),
        'n_dead_tup', CASE
            WHEN EXTRACT(hour FROM ts) BETWEEN 9 AND 21 THEN 8000 + FLOOR(random() * 5000)
            ELSE 3000 + FLOOR(random() * 2000)
        END,
        'last_vacuum', (ts - interval '12 hours')::text,
        'last_autovacuum', (ts - interval '4 hours')::text,
        'n_tup_ins', FLOOR(200 + random() * 600),
        'n_tup_upd', FLOOR(1000 + random() * 3000),           -- lots of last_seen updates
        'n_tup_del', FLOOR(100 + random() * 500),
        'table_size_bytes', 41943040 + FLOOR(random() * 10485760)  -- 40-50 MB (very bloated)
    ),
    jsonb_build_object('schema', 'public')
FROM generate_series(now() - interval '7 days', now(), interval '5 minutes') AS ts;

-- audit_log: append-only, grows fast, no dead tuples
INSERT INTO table_stats (time, dbname, data, tag_data)
SELECT ts, 'shopverse',
    jsonb_build_object(
        'table_name', 'audit_log',
        'seq_scan', FLOOR(5 + random() * 20),
        'idx_scan', FLOOR(100 + random() * 500),
        'n_live_tup', 50000 + FLOOR((EXTRACT(epoch FROM ts - (now() - interval '7 days')) / 86400) * 7000),
        'n_dead_tup', FLOOR(random() * 50),                   -- almost no dead tuples
        'last_vacuum', (ts - interval '1 hour')::text,
        'last_autovacuum', (ts - interval '30 minutes')::text,
        'n_tup_ins', FLOOR(200 + random() * 1000),
        'n_tup_upd', 0,                                        -- never updated
        'n_tup_del', 0,                                        -- never deleted
        'table_size_bytes', 104857600 + FLOOR((EXTRACT(epoch FROM ts - (now() - interval '7 days')) / 86400) * 15000000)  -- grows ~15MB/day
    ),
    jsonb_build_object('schema', 'public')
FROM generate_series(now() - interval '7 days', now(), interval '5 minutes') AS ts;

-- products: low write, heavy read
INSERT INTO table_stats (time, dbname, data, tag_data)
SELECT ts, 'shopverse',
    jsonb_build_object(
        'table_name', 'products',
        'seq_scan', FLOOR(2 + random() * 5),
        'idx_scan', FLOOR(10000 + random() * 30000),           -- heavily indexed reads
        'n_live_tup', 500,
        'n_dead_tup', FLOOR(random() * 10),
        'last_vacuum', (ts - interval '30 minutes')::text,
        'last_autovacuum', (ts - interval '15 minutes')::text,
        'n_tup_ins', FLOOR(random() * 2),
        'n_tup_upd', FLOOR(5 + random() * 20),                 -- price updates
        'n_tup_del', 0,
        'table_size_bytes', 524288 + FLOOR(random() * 65536)   -- ~512 KB stable
    ),
    jsonb_build_object('schema', 'public')
FROM generate_series(now() - interval '7 days', now(), interval '5 minutes') AS ts;

-- payments: write-heavy during peak, important for business
INSERT INTO table_stats (time, dbname, data, tag_data)
SELECT ts, 'shopverse',
    jsonb_build_object(
        'table_name', 'payments',
        'seq_scan', FLOOR(3 + random() * 8),
        'idx_scan', FLOOR(3000 + random() * 8000),
        'n_live_tup', 25000 + FLOOR(random() * 100),
        'n_dead_tup', FLOOR(50 + random() * 150),
        'last_vacuum', (ts - interval '1 hour')::text,
        'last_autovacuum', (ts - interval '20 minutes')::text,
        'n_tup_ins', CASE WHEN EXTRACT(hour FROM ts) BETWEEN 9 AND 21 THEN FLOOR(50 + random() * 150) ELSE FLOOR(5 + random() * 15) END,
        'n_tup_upd', FLOOR(20 + random() * 60),
        'n_tup_del', 0,
        'table_size_bytes', 31457280 + FLOOR(random() * 2097152)  -- ~30-32 MB
    ),
    jsonb_build_object('schema', 'public')
FROM generate_series(now() - interval '7 days', now(), interval '5 minutes') AS ts;

-- ── cpu_load ────────────────────────────────────────────────────────────────
INSERT INTO cpu_load (time, dbname, data, tag_data)
SELECT
    ts,
    'shopverse',
    jsonb_build_object(
        'cpu_utilization', ROUND((
            CASE
                WHEN EXTRACT(hour FROM ts) BETWEEN 11 AND 13 THEN 55 + random() * 25   -- lunch peak: 55-80%
                WHEN EXTRACT(hour FROM ts) BETWEEN 17 AND 19 THEN 50 + random() * 20   -- evening peak: 50-70%
                WHEN EXTRACT(hour FROM ts) BETWEEN 9 AND 21  THEN 25 + random() * 25   -- business hours: 25-50%
                WHEN EXTRACT(hour FROM ts) = 3               THEN 40 + random() * 30   -- maintenance spike: 40-70%
                ELSE 5 + random() * 10                                                  -- night: 5-15%
            END
        )::numeric, 1),
        'load_1min',  ROUND((
            CASE
                WHEN EXTRACT(hour FROM ts) BETWEEN 11 AND 13 THEN 3.0 + random() * 2
                WHEN EXTRACT(hour FROM ts) BETWEEN 9 AND 21  THEN 1.5 + random() * 1.5
                ELSE 0.3 + random() * 0.5
            END
        )::numeric, 2),
        'load_5min',  ROUND((
            CASE
                WHEN EXTRACT(hour FROM ts) BETWEEN 10 AND 20 THEN 1.5 + random() * 1.5
                ELSE 0.2 + random() * 0.4
            END
        )::numeric, 2),
        'load_15min', ROUND((1.0 + random() * 1.0)::numeric, 2)
    ),
    jsonb_build_object('server', 'prod-db-01', 'cores', 8)
FROM generate_series(now() - interval '7 days', now(), interval '5 minutes') AS ts;

-- ── db_size (grows over the week) ───────────────────────────────────────────
INSERT INTO
    db_size (time, dbname, data, tag_data)
SELECT
    ts,
    'shopverse',
    jsonb_build_object (
        'db_size_bytes',
        536870912 + FLOOR(
            (
                EXTRACT(
                    epoch
                    FROM ts - (now() - interval '7 days')
                ) / 86400
            ) * 8388608 -- grows ~8MB/day
            + random () * 1048576
        ),
        'temp_bytes',
        CASE
            WHEN EXTRACT(
                hour
                FROM ts
            ) BETWEEN 9 AND 21  THEN FLOOR(random () * 10485760)
            ELSE FLOOR(random () * 1048576)
        END,
        'table_count',
        17,
        'index_count',
        24,
        'active_connections',
        CASE
            WHEN EXTRACT(
                hour
                FROM ts
            ) BETWEEN 10 AND 20  THEN 40 + FLOOR(random () * 30)
            ELSE 8 + FLOOR(random () * 8)
        END
    ),
    jsonb_build_object ('server', 'prod-db-01')
FROM generate_series (
        now() - interval '7 days', now(), interval '5 minutes'
    ) AS ts;

-- ── bgwriter / checkpoint stats ─────────────────────────────────────────────
INSERT INTO
    bgwriter (time, dbname, data, tag_data)
SELECT
    ts,
    'shopverse',
    jsonb_build_object (
        'checkpoints_timed',
        FLOOR(1 + random () * 2),
        'checkpoints_req',
        CASE
            WHEN random () < 0.1 THEN 1
            ELSE 0
        END, -- occasional forced checkpoints
        'buffers_checkpoint',
        FLOOR(500 + random () * 2000),
        'buffers_clean',
        FLOOR(100 + random () * 500),
        'buffers_backend',
        CASE
            WHEN EXTRACT(
                hour
                FROM ts
            ) BETWEEN 9 AND 21  THEN FLOOR(50 + random () * 200)
            ELSE FLOOR(5 + random () * 30)
        END,
        'maxwritten_clean',
        CASE
            WHEN random () < 0.02 THEN 1
            ELSE 0
        END,
        'buffers_alloc',
        FLOOR(1000 + random () * 3000)
    ),
    jsonb_build_object ('server', 'prod-db-01')
FROM generate_series (
        now() - interval '7 days', now(), interval '5 minutes'
    ) AS ts;

-- ── WAL ─────────────────────────────────────────────────────────────────────
INSERT INTO
    wal (time, dbname, data, tag_data)
SELECT
    ts,
    'shopverse',
    jsonb_build_object (
        'wal_bytes',
        FLOOR(
            CASE
                WHEN EXTRACT(
                    hour
                    FROM ts
                ) BETWEEN 9 AND 21  THEN 5000000 + random () * 15000000
                WHEN EXTRACT(
                    hour
                    FROM ts
                ) = 3 THEN 10000000 + random () * 20000000 -- maintenance WAL spike
                ELSE 500000 + random () * 2000000
            END
        ),
        'wal_records',
        FLOOR(
            CASE
                WHEN EXTRACT(
                    hour
                    FROM ts
                ) BETWEEN 9 AND 21  THEN 5000 + random () * 15000
                ELSE 500 + random () * 2000
            END
        ),
        'wal_fpi',
        FLOOR(100 + random () * 500)
    ),
    jsonb_build_object ('server', 'prod-db-01')
FROM generate_series (
        now() - interval '7 days', now(), interval '5 minutes'
    ) AS ts;

-- ── backends ────────────────────────────────────────────────────────────────
INSERT INTO backends (time, dbname, data, tag_data)
SELECT
    ts,
    'shopverse',
    jsonb_build_object(
        'total',            CASE WHEN EXTRACT(hour FROM ts) BETWEEN 10 AND 20 THEN 50 + FLOOR(random()*30) ELSE 10 + FLOOR(random()*8) END,
        'active',           CASE WHEN EXTRACT(hour FROM ts) BETWEEN 10 AND 20 THEN 15 + FLOOR(random()*20) ELSE 2 + FLOOR(random()*3) END,
        'idle',             CASE WHEN EXTRACT(hour FROM ts) BETWEEN 10 AND 20 THEN 25 + FLOOR(random()*15) ELSE 5 + FLOOR(random()*5) END,
        'idle_in_tx',       CASE WHEN EXTRACT(hour FROM ts) BETWEEN 12 AND 14 THEN FLOOR(random()*5) ELSE 0 END,
        'waiting',          CASE WHEN random() < 0.08 THEN FLOOR(1 + random()*2) ELSE 0 END,
        'max_connections',  100,
        'connection_pct',   CASE WHEN EXTRACT(hour FROM ts) BETWEEN 10 AND 20 THEN ROUND((50+random()*30)::numeric,1) ELSE ROUND((10+random()*8)::numeric,1) END
    ),
    jsonb_build_object('server', 'prod-db-01')
FROM generate_series(now() - interval '7 days', now(), interval '5 minutes') AS ts;

-- ── index_stats ─────────────────────────────────────────────────────────────
-- Report on key indexes
INSERT INTO
    index_stats (time, dbname, data, tag_data)
SELECT
    ts,
    'shopverse',
    jsonb_build_object (
        'index_name',
        idx_name,
        'table_name',
        tbl_name,
        'idx_scan',
        FLOOR(
            base_scans + random () * base_scans
        ),
        'idx_tup_read',
        FLOOR(
            (base_scans * 3) + random () * (base_scans * 5)
        ),
        'idx_tup_fetch',
        FLOOR(
            (base_scans * 2) + random () * (base_scans * 3)
        ),
        'idx_size_bytes',
        idx_size
    ),
    jsonb_build_object ('schema', 'public')
FROM generate_series (
        now() - interval '7 days', now(), interval '30 minutes'
    ) AS ts
    CROSS JOIN (
        VALUES (
                'idx_orders_customer', 'orders', 2000, 2097152
            ), (
                'idx_orders_status', 'orders', 3000, 1048576
            ), (
                'idx_orders_created', 'orders', 1500, 2097152
            ), (
                'idx_order_items_order', 'order_items', 4000, 3145728
            ), (
                'idx_order_items_product', 'order_items', 2500, 2097152
            ), (
                'idx_products_category', 'products', 8000, 524288
            ), (
                'idx_products_price', 'products', 5000, 524288
            ), (
                'idx_payments_order', 'payments', 2000, 1572864
            ), (
                'idx_reviews_product', 'reviews', 6000, 1048576
            ), (
                'idx_sessions_customer', 'user_sessions', 3000, 2097152
            ), (
                'idx_audit_time', 'audit_log', 500, 4194304
            ), (
                'idx_customers_email', 'customers', 10000, 1572864
            )
    ) AS indexes (
        idx_name, tbl_name, base_scans, idx_size
    );

-- ── Final stats ─────────────────────────────────────────────────────────────
DO $$
DECLARE
    r RECORD;
    total BIGINT := 0;
BEGIN
    RAISE NOTICE '==========================================';
    RAISE NOTICE '  pgwatch_metrics populated for shopverse';
    RAISE NOTICE '==========================================';
    FOR r IN
        SELECT relname, n_live_tup
        FROM pg_stat_user_tables
        WHERE schemaname = 'public'
        ORDER BY n_live_tup DESC
    LOOP
        total := total + COALESCE(r.n_live_tup, 0);
        RAISE NOTICE '  %-25s  % 8s rows', r.relname, r.n_live_tup;
    END LOOP;
    RAISE NOTICE '  ─────────────────────────────────────';
    RAISE NOTICE '  TOTAL                     % 8s rows', total;
END $$;