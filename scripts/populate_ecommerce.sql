-- ============================================================================
--  POPULATE shopverse  –  Realistic e-commerce data
-- ============================================================================
\c shopverse

-- ── Warehouses ──────────────────────────────────────────────────────────────
INSERT INTO
    warehouses (name, city, country, capacity)
VALUES (
        'East Coast Hub',
        'Newark',
        'US',
        50000
    ),
    (
        'West Coast Hub',
        'Los Angeles',
        'US',
        40000
    ),
    (
        'Europe Central',
        'Frankfurt',
        'DE',
        30000
    );

-- ── Categories ──────────────────────────────────────────────────────────────
INSERT INTO
    categories (
        name,
        slug,
        parent_id,
        description
    )
VALUES (
        'Electronics',
        'electronics',
        NULL,
        'Phones, laptops, accessories'
    ),
    (
        'Phones',
        'phones',
        1,
        'Smartphones and feature phones'
    ),
    (
        'Laptops',
        'laptops',
        1,
        'Notebooks and ultrabooks'
    ),
    (
        'Accessories',
        'accessories',
        1,
        'Cables, cases, chargers'
    ),
    (
        'Clothing',
        'clothing',
        NULL,
        'Mens and womens apparel'
    ),
    (
        'Men',
        'mens-clothing',
        5,
        'Mens fashion'
    ),
    (
        'Women',
        'womens-clothing',
        5,
        'Womens fashion'
    ),
    (
        'Home & Garden',
        'home-garden',
        NULL,
        'Furniture, decor, tools'
    ),
    (
        'Furniture',
        'furniture',
        8,
        'Sofas, tables, chairs'
    ),
    (
        'Kitchen',
        'kitchen',
        8,
        'Cookware and appliances'
    ),
    (
        'Books',
        'books',
        NULL,
        'Physical and digital books'
    ),
    (
        'Sports',
        'sports',
        NULL,
        'Equipment and apparel'
    ),
    (
        'Beauty',
        'beauty',
        NULL,
        'Skincare, makeup, fragrance'
    ),
    (
        'Toys',
        'toys',
        NULL,
        'Childrens toys and games'
    ),
    (
        'Groceries',
        'groceries',
        NULL,
        'Food and beverages'
    );

-- ── Products (500 products) ─────────────────────────────────────────────────
INSERT INTO products (sku, name, description, category_id, price, cost_price, weight_kg)
SELECT
    'SKU-' || LPAD(n::text, 5, '0'),
    (ARRAY['Premium','Ultra','Pro','Classic','Eco','Smart','Elite','Basic','Deluxe','Mini'])[1 + (n % 10)]
    || ' ' ||
    (ARRAY['Widget','Gadget','Device','Tool','Kit','Pack','Set','Bundle','System','Unit'])[1 + ((n/10) % 10)]
    || ' ' ||
    (ARRAY['Alpha','Beta','Gamma','Delta','Omega','X','Z','Plus','Max','Neo'])[1 + ((n/100) % 10)],
    'High quality product #' || n || '. Designed for everyday use with premium materials.',
    1 + (n % 15),                                       -- category_id 1-15
    ROUND((10 + random() * 990)::numeric, 2),           -- price $10-$1000
    ROUND((5 + random() * 400)::numeric, 2),            -- cost $5-$405
    ROUND((0.1 + random() * 25)::numeric, 2)            -- weight 0.1-25 kg
FROM generate_series(1, 500) AS n;

-- ── Customers (10,000) ──────────────────────────────────────────────────────
INSERT INTO customers (email, first_name, last_name, password_hash, phone, is_verified, loyalty_points, created_at, last_login)
SELECT
    'user' || n || '@' ||
    (ARRAY['gmail.com','yahoo.com','outlook.com','hotmail.com','proton.me'])[1 + (n % 5)],
    (ARRAY['James','Mary','Robert','Patricia','John','Jennifer','Michael','Linda','David','Elizabeth',
           'William','Barbara','Richard','Susan','Joseph','Jessica','Thomas','Sarah','Charles','Karen',
           'Ahmed','Fatima','Wei','Yuki','Raj','Priya','Carlos','Maria','Olga','Sven'])[1 + (n % 30)],
    (ARRAY['Smith','Johnson','Williams','Brown','Jones','Garcia','Miller','Davis','Rodriguez','Martinez',
           'Hernandez','Lopez','Gonzalez','Wilson','Anderson','Thomas','Taylor','Moore','Jackson','Martin',
           'Lee','Chen','Kumar','Patel','Kim','Singh','Ali','Mohamed','Hansen','Mueller'])[1 + (n % 30)],
    md5(random()::text),
    '+1-' || (200 + (n % 800))::text || '-' || LPAD((n % 10000)::text, 4, '0'),
    n % 3 != 0,                                                     -- 66% verified
    FLOOR(random() * 5000),                                         -- loyalty 0-5000
    now() - (random() * interval '730 days'),                       -- created 0-2 years ago
    now() - (random() * interval '30 days')                         -- last login 0-30 days
FROM generate_series(1, 10000) AS n;

-- ── Addresses (15,000 — 1.5 per customer avg) ──────────────────────────────
INSERT INTO addresses (customer_id, label, line1, city, state, zip, country, is_default)
SELECT
    1 + (n % 10000),
    (ARRAY['home','work','other'])[1 + (n % 3)],
    (100 + n % 9900)::text || ' ' ||
    (ARRAY['Oak','Maple','Pine','Cedar','Elm','Main','First','Park','Lake','Hill'])[1 + (n % 10)] ||
    ' ' ||
    (ARRAY['St','Ave','Blvd','Dr','Ln','Rd','Way','Ct','Pl','Cir'])[1 + ((n/10) % 10)],
    (ARRAY['New York','Los Angeles','Chicago','Houston','Phoenix','Philadelphia','San Antonio',
           'San Diego','Dallas','Austin','Seattle','Denver','Boston','Nashville','Portland'])[1 + (n % 15)],
    (ARRAY['NY','CA','IL','TX','AZ','PA','TX','CA','TX','TX','WA','CO','MA','TN','OR'])[1 + (n % 15)],
    LPAD((10000 + n % 90000)::text, 5, '0'),
    'US',
    n <= 10000  -- first address per customer is default
FROM generate_series(1, 15000) AS n;

-- ── Coupons ─────────────────────────────────────────────────────────────────
INSERT INTO
    coupons (
        code,
        discount_pct,
        discount_amt,
        min_order,
        max_uses,
        valid_from,
        valid_until
    )
VALUES (
        'WELCOME10',
        10,
        NULL,
        0,
        NULL,
        now() - interval '90 days',
        now() + interval '90 days'
    ),
    (
        'SAVE20',
        20,
        NULL,
        50.00,
        1000,
        now() - interval '30 days',
        now() + interval '30 days'
    ),
    (
        'FLAT15OFF',
        NULL,
        15,
        30.00,
        500,
        now() - interval '15 days',
        now() + interval '15 days'
    ),
    (
        'VIP50',
        50,
        NULL,
        100.00,
        100,
        now() - interval '7 days',
        now() + interval '7 days'
    ),
    (
        'FREESHIP',
        NULL,
        0,
        25.00,
        NULL,
        now() - interval '60 days',
        now() + interval '60 days'
    ),
    (
        'SUMMER25',
        25,
        NULL,
        75.00,
        2000,
        now() - interval '10 days',
        now() + interval '50 days'
    ),
    (
        'FLASH30',
        30,
        NULL,
        40.00,
        300,
        now() - interval '2 days',
        now() + interval '5 days'
    ),
    (
        'LOYALTY500',
        NULL,
        25,
        0,
        NULL,
        now() - interval '180 days',
        now() + interval '180 days'
    );

-- ── Orders (25,000 over the last 90 days) ───────────────────────────────────
INSERT INTO orders (customer_id, shipping_addr, status, subtotal, tax, shipping_cost, discount, total, created_at, updated_at)
SELECT
    1 + (n % 10000),                                                -- customer_id
    1 + (n % 15000),                                                -- address
    (ARRAY['pending','confirmed','processing','shipped','delivered',
           'delivered','delivered','delivered','cancelled','returned']
    )[1 + (n % 10)]::order_status,                                  -- mostly delivered
    ROUND((20 + random() * 480)::numeric, 2) AS subtotal,           -- $20-$500
    0, 0, 0, 0,                                                     -- computed below
    now() - (random() * interval '90 days'),                        -- order date
    now() - (random() * interval '30 days')                         -- updated
FROM generate_series(1, 25000) AS n;

-- Fix order totals
UPDATE orders
SET
    tax = ROUND(subtotal * 0.08, 2),
    shipping_cost = CASE
        WHEN subtotal > 50 THEN 0
        ELSE 9.99
    END,
    discount = CASE
        WHEN random () < 0.2 THEN ROUND(subtotal * 0.1, 2)
        ELSE 0
    END,
    total = subtotal + ROUND(subtotal * 0.08, 2) + CASE
        WHEN subtotal > 50 THEN 0
        ELSE 9.99
    END - CASE
        WHEN random () < 0.2 THEN ROUND(subtotal * 0.1, 2)
        ELSE 0
    END;

-- ── Order Items (62,500 — avg 2.5 per order) ───────────────────────────────
INSERT INTO
    order_items (
        order_id,
        product_id,
        quantity,
        unit_price,
        discount,
        total
    )
SELECT
    1 + (n % 25000), -- order_id
    1 + (n % 500), -- product_id
    1 + (n % 4), -- qty 1-4
    p.price,
    CASE
        WHEN random () < 0.15 THEN ROUND(p.price * 0.1, 2)
        ELSE 0
    END,
    0 -- trigger computes
FROM
    generate_series (1, 62500) AS n
    JOIN products p ON p.id = 1 + (n % 500);

-- ── Payments (25,000 — one per order) ───────────────────────────────────────
INSERT INTO payments (order_id, method, status, amount, transaction_id, created_at, gateway_resp)
SELECT
    o.id,
    (ARRAY['credit_card','credit_card','credit_card','debit_card','paypal','bank_transfer'])[1 + (o.id % 6)]::payment_method,
    CASE
        WHEN o.status IN ('delivered','shipped','processing','confirmed') THEN 'captured'::payment_status
        WHEN o.status = 'pending' THEN 'authorized'::payment_status
        WHEN o.status = 'cancelled' THEN 'failed'::payment_status
        WHEN o.status = 'refunded' THEN 'refunded'::payment_status
        ELSE 'captured'::payment_status
    END,
    o.total,
    'TXN-' || md5(o.id::text || random()::text),
    o.created_at + interval '2 minutes',
    jsonb_build_object(
        'processor', (ARRAY['stripe','square','adyen'])[1 + (o.id % 3)],
        'approval_code', UPPER(substring(md5(o.id::text) for 8)),
        'risk_score', ROUND((random() * 100)::numeric, 1)
    )
FROM orders o;

-- ── Reviews (8,000) ─────────────────────────────────────────────────────────
INSERT INTO reviews (product_id, customer_id, rating, title, body, is_verified, helpful, created_at)
SELECT
    1 + (n % 500),
    1 + ((n * 7) % 10000),                                         -- spread across customers
    (ARRAY[5,4,4,5,3,4,5,4,2,5])[1 + (n % 10)],                   -- skewed positive
    (ARRAY['Great product!','Exactly what I needed','Good value','Not bad','Love it!',
           'Decent quality','Amazing!','Pretty good','Could be better','Excellent'])[1 + (n % 10)],
    'This is my honest review after using the product for ' ||
    (1 + n % 12)::text || ' weeks. Overall I am ' ||
    (ARRAY['very satisfied','happy','pleased','content','impressed'])[1 + (n % 5)] ||
    ' with the purchase.',
    n % 2 = 0,                                                      -- 50% verified
    FLOOR(random() * 50),                                           -- helpful votes
    now() - (random() * interval '60 days')
FROM generate_series(1, 8000) AS n
ON CONFLICT (product_id, customer_id) DO NOTHING;

-- ── Cart Items (2,000 active) ───────────────────────────────────────────────
INSERT INTO
    cart_items (
        customer_id,
        product_id,
        quantity,
        added_at
    )
SELECT 1 + (n % 10000), 1 + (n % 500), 1 + (n % 3), now() - (random () * interval '7 days')
FROM
    generate_series (1, 2000) AS n ON CONFLICT (customer_id, product_id) DO NOTHING;

-- ── Sessions (20,000 — high churn) ─────────────────────────────────────────
INSERT INTO user_sessions (customer_id, ip_address, user_agent, started_at, last_seen, expired)
SELECT
    1 + (n % 10000),
    ('192.168.' || (n % 256)::text || '.' || ((n/256) % 256)::text)::inet,
    (ARRAY[
        'Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120.0',
        'Mozilla/5.0 (Macintosh; Intel Mac OS X) Safari/17.2',
        'Mozilla/5.0 (iPhone; CPU iPhone OS 17_2) Safari/604.1',
        'Mozilla/5.0 (Linux; Android 14) Chrome/120.0',
        'Mozilla/5.0 (X11; Linux x86_64) Firefox/121.0'
    ])[1 + (n % 5)],
    now() - (random() * interval '14 days'),
    now() - (random() * interval '7 days'),
    n > 15000                                                       -- 75% active, 25% expired
FROM generate_series(1, 20000) AS n;

-- ── Inventory ───────────────────────────────────────────────────────────────
INSERT INTO
    inventory (
        product_id,
        warehouse_id,
        quantity,
        reserved,
        reorder_level,
        last_restocked
    )
SELECT
    p.id,
    1 + (p.id % 3), -- distribute across 3 warehouses
    CASE
        WHEN random () < 0.05 THEN 0 -- 5% out of stock
        WHEN random () < 0.15 THEN FLOOR(random () * 5) -- 10% low stock
        ELSE FLOOR(20 + random () * 480) -- normal stock
    END,
    FLOOR(random () * 10),
    FLOOR(5 + random () * 20),
    now() - (
        random () * interval '30 days'
    )
FROM products p;

-- ── Audit Log (50,000 recent entries) ───────────────────────────────────────
INSERT INTO audit_log (table_name, record_id, action, new_data, performed_by, performed_at)
SELECT
    (ARRAY['orders','products','customers','payments','inventory','reviews','cart_items'])[1 + (n % 7)],
    1 + (n % 10000),
    (ARRAY['INSERT','UPDATE','UPDATE','UPDATE','INSERT','UPDATE','DELETE'])[1 + (n % 7)],
    jsonb_build_object('change', 'automated entry #' || n),
    1 + (n % 10000),
    now() - (random() * interval '30 days')
FROM generate_series(1, 50000) AS n;

-- ── Create dead tuples intentionally (for realistic table_stats) ────────────
-- Simulate abandoned cart cleanup
UPDATE cart_items
SET
    quantity = quantity
WHERE
    added_at < now() - interval '3 days';

DELETE FROM cart_items WHERE added_at < now() - interval '5 days';

-- Simulate session expiry churn
UPDATE user_sessions
SET
    expired = true
WHERE
    last_seen < now() - interval '3 days';

UPDATE user_sessions
SET
    last_seen = now()
WHERE
    NOT expired
    AND random () < 0.3;

-- Simulate order status transitions
UPDATE orders
SET
    status = 'confirmed'
WHERE
    status = 'pending'
    AND random () < 0.5;

UPDATE orders
SET
    status = 'processing'
WHERE
    status = 'confirmed'
    AND random () < 0.5;

UPDATE orders
SET
    status = 'shipped'
WHERE
    status = 'processing'
    AND random () < 0.5;

-- ── Analyze all tables for accurate stats ───────────────────────────────────
ANALYZE;

-- ── Summary ─────────────────────────────────────────────────────────────────
DO $$
DECLARE
    r RECORD;
BEGIN
    RAISE NOTICE '========================================';
    RAISE NOTICE '  shopverse database populated!';
    RAISE NOTICE '========================================';
    FOR r IN
        SELECT relname, n_live_tup, n_dead_tup
        FROM pg_stat_user_tables
        WHERE schemaname = 'public'
        ORDER BY n_live_tup DESC
    LOOP
        RAISE NOTICE '  %-20s  live=% 8s  dead=% 6s', r.relname, r.n_live_tup, r.n_dead_tup;
    END LOOP;
END $$;