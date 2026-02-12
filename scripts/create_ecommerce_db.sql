-- ============================================================================
--  E-COMMERCE DATABASE  –  "shopverse"
--  A realistic PostgreSQL database with meaningful tables, relations, indexes,
--  triggers, and views designed to produce interesting monitoring metrics.
-- ============================================================================

-- Run as superuser / postgres
DROP DATABASE IF EXISTS shopverse;

CREATE DATABASE shopverse OWNER pgwatch;

\c shopverse

-- Grant privileges
ALTER DEFAULT PRIVILEGES IN SCHEMA public
GRANT ALL ON TABLES TO pgwatch;

ALTER DEFAULT PRIVILEGES IN SCHEMA public
GRANT ALL ON SEQUENCES TO pgwatch;

-- ============================================================================
--  TABLES
-- ============================================================================

-- 1. Categories (self-referencing for hierarchy)
CREATE TABLE categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(120) NOT NULL UNIQUE,
    parent_id INT REFERENCES categories (id) ON DELETE SET NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 2. Products
CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    sku VARCHAR(40) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category_id INT NOT NULL REFERENCES categories (id),
    price NUMERIC(10, 2) NOT NULL CHECK (price >= 0),
    cost_price NUMERIC(10, 2) CHECK (cost_price >= 0),
    weight_kg NUMERIC(6, 2),
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_products_category ON products (category_id);

CREATE INDEX idx_products_price ON products (price);

CREATE INDEX idx_products_active ON products (is_active)
WHERE
    is_active;

-- 3. Inventory (one row per product per warehouse)
CREATE TABLE warehouses (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    city VARCHAR(100) NOT NULL,
    country VARCHAR(60) NOT NULL DEFAULT 'US',
    capacity INT NOT NULL DEFAULT 10000
);

CREATE TABLE inventory (
    id SERIAL PRIMARY KEY,
    product_id INT NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    warehouse_id INT NOT NULL REFERENCES warehouses (id),
    quantity INT NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    reserved INT NOT NULL DEFAULT 0 CHECK (reserved >= 0),
    reorder_level INT NOT NULL DEFAULT 10,
    last_restocked TIMESTAMPTZ,
    UNIQUE (product_id, warehouse_id)
);

CREATE INDEX idx_inventory_low_stock ON inventory (quantity)
WHERE
    quantity < 10;

-- 4. Customers
CREATE TABLE customers (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    phone VARCHAR(30),
    is_verified BOOLEAN NOT NULL DEFAULT false,
    loyalty_points INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_login TIMESTAMPTZ
);

CREATE INDEX idx_customers_email ON customers (email);

CREATE INDEX idx_customers_name ON customers (last_name, first_name);

-- 5. Addresses
CREATE TABLE addresses (
    id SERIAL PRIMARY KEY,
    customer_id INT NOT NULL REFERENCES customers (id) ON DELETE CASCADE,
    label VARCHAR(40) DEFAULT 'home',
    line1 VARCHAR(200) NOT NULL,
    line2 VARCHAR(200),
    city VARCHAR(100) NOT NULL,
    state VARCHAR(60),
    zip VARCHAR(20),
    country VARCHAR(60) NOT NULL DEFAULT 'US',
    is_default BOOLEAN NOT NULL DEFAULT false
);

CREATE INDEX idx_addresses_customer ON addresses (customer_id);

-- 6. Orders
CREATE TYPE order_status AS ENUM (
    'pending', 'confirmed', 'processing', 'shipped', 'delivered',
    'cancelled', 'returned', 'refunded'
);

CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    customer_id INT NOT NULL REFERENCES customers (id),
    shipping_addr INT REFERENCES addresses (id),
    status order_status NOT NULL DEFAULT 'pending',
    subtotal NUMERIC(12, 2) NOT NULL DEFAULT 0,
    tax NUMERIC(10, 2) NOT NULL DEFAULT 0,
    shipping_cost NUMERIC(10, 2) NOT NULL DEFAULT 0,
    discount NUMERIC(10, 2) NOT NULL DEFAULT 0,
    total NUMERIC(12, 2) NOT NULL DEFAULT 0,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_orders_customer ON orders (customer_id);

CREATE INDEX idx_orders_status ON orders (status);

CREATE INDEX idx_orders_created ON orders (created_at DESC);

-- 7. Order Items
CREATE TABLE order_items (
    id SERIAL PRIMARY KEY,
    order_id INT NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    product_id INT NOT NULL REFERENCES products (id),
    quantity INT NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(10, 2) NOT NULL,
    discount NUMERIC(10, 2) NOT NULL DEFAULT 0,
    total NUMERIC(12, 2) NOT NULL
);

CREATE INDEX idx_order_items_order ON order_items (order_id);

CREATE INDEX idx_order_items_product ON order_items (product_id);

-- 8. Payments
CREATE TYPE payment_method AS ENUM ('credit_card', 'debit_card', 'paypal', 'bank_transfer', 'crypto', 'cash_on_delivery');

CREATE TYPE payment_status AS ENUM ('pending', 'authorized', 'captured', 'failed', 'refunded');

CREATE TABLE payments (
    id SERIAL PRIMARY KEY,
    order_id INT NOT NULL REFERENCES orders (id),
    method payment_method NOT NULL,
    status payment_status NOT NULL DEFAULT 'pending',
    amount NUMERIC(12, 2) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'USD',
    transaction_id VARCHAR(100),
    gateway_resp JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_payments_order ON payments (order_id);

CREATE INDEX idx_payments_status ON payments (status);

-- 9. Reviews
CREATE TABLE reviews (
    id SERIAL PRIMARY KEY,
    product_id INT NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    customer_id INT NOT NULL REFERENCES customers (id),
    rating SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    title VARCHAR(200),
    body TEXT,
    is_verified BOOLEAN NOT NULL DEFAULT false,
    helpful INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (product_id, customer_id)
);

CREATE INDEX idx_reviews_product ON reviews (product_id);

CREATE INDEX idx_reviews_rating ON reviews (rating);

-- 10. Shopping Cart (ephemeral, creates locks & bloat)
CREATE TABLE cart_items (
    id SERIAL PRIMARY KEY,
    customer_id INT NOT NULL REFERENCES customers (id) ON DELETE CASCADE,
    product_id INT NOT NULL REFERENCES products (id),
    quantity INT NOT NULL DEFAULT 1 CHECK (quantity > 0),
    added_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (customer_id, product_id)
);

-- 11. Sessions (high churn table — creates dead tuples)
CREATE TABLE user_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    customer_id INT REFERENCES customers (id) ON DELETE CASCADE,
    ip_address INET,
    user_agent TEXT,
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen TIMESTAMPTZ NOT NULL DEFAULT now(),
    expired BOOLEAN NOT NULL DEFAULT false
);

CREATE INDEX idx_sessions_customer ON user_sessions (customer_id);

CREATE INDEX idx_sessions_active ON user_sessions (expired)
WHERE
    NOT expired;

-- 12. Audit Log (append-only, grows fast)
CREATE TABLE audit_log (
    id BIGSERIAL PRIMARY KEY,
    table_name VARCHAR(60) NOT NULL,
    record_id INT NOT NULL,
    action VARCHAR(10) NOT NULL, -- INSERT, UPDATE, DELETE
    old_data JSONB,
    new_data JSONB,
    performed_by INT REFERENCES customers (id),
    performed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_audit_table ON audit_log (table_name, record_id);

CREATE INDEX idx_audit_time ON audit_log (performed_at DESC);

-- 13. Product search / full-text index
CREATE TABLE product_search (
    product_id INT PRIMARY KEY REFERENCES products (id) ON DELETE CASCADE,
    tsv tsvector NOT NULL
);

CREATE INDEX idx_product_search_tsv ON product_search USING gin (tsv);

-- 14. Coupons / Promotions
CREATE TABLE coupons (
    id SERIAL PRIMARY KEY,
    code VARCHAR(30) NOT NULL UNIQUE,
    discount_pct NUMERIC(5, 2) CHECK (
        discount_pct BETWEEN 0 AND 100
    ),
    discount_amt NUMERIC(10, 2),
    min_order NUMERIC(10, 2) DEFAULT 0,
    max_uses INT,
    used_count INT NOT NULL DEFAULT 0,
    valid_from TIMESTAMPTZ NOT NULL DEFAULT now(),
    valid_until TIMESTAMPTZ,
    is_active BOOLEAN NOT NULL DEFAULT true
);

-- ============================================================================
--  VIEWS
-- ============================================================================

CREATE VIEW v_order_summary AS
SELECT
    o.id AS order_id,
    c.email,
    c.first_name || ' ' || c.last_name AS customer_name,
    o.status,
    o.total,
    o.created_at,
    COUNT(oi.id) AS item_count,
    p.method AS payment_method,
    p.status AS payment_status
FROM
    orders o
    JOIN customers c ON c.id = o.customer_id
    LEFT JOIN order_items oi ON oi.order_id = o.id
    LEFT JOIN payments p ON p.order_id = o.id
GROUP BY
    o.id,
    c.email,
    c.first_name,
    c.last_name,
    o.status,
    o.total,
    o.created_at,
    p.method,
    p.status;

CREATE VIEW v_product_performance AS
SELECT
    p.id,
    p.name,
    p.sku,
    cat.name AS category,
    p.price,
    COALESCE(SUM(oi.quantity), 0) AS total_sold,
    COALESCE(SUM(oi.total), 0) AS total_revenue,
    COALESCE(AVG(r.rating), 0) AS avg_rating,
    COUNT(DISTINCT r.id) AS review_count
FROM
    products p
    JOIN categories cat ON cat.id = p.category_id
    LEFT JOIN order_items oi ON oi.product_id = p.id
    LEFT JOIN reviews r ON r.product_id = p.id
GROUP BY
    p.id,
    p.name,
    p.sku,
    cat.name,
    p.price;

CREATE VIEW v_inventory_status AS
SELECT
    p.sku,
    p.name,
    w.name AS warehouse,
    i.quantity,
    i.reserved,
    i.quantity - i.reserved AS available,
    CASE
        WHEN i.quantity = 0 THEN 'OUT_OF_STOCK'
        WHEN i.quantity < i.reorder_level THEN 'LOW_STOCK'
        ELSE 'IN_STOCK'
    END AS status
FROM
    inventory i
    JOIN products p ON p.id = i.product_id
    JOIN warehouses w ON w.id = i.warehouse_id;

-- ============================================================================
--  FUNCTIONS & TRIGGERS
-- ============================================================================

-- Auto-update updated_at on products
CREATE OR REPLACE FUNCTION trg_set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_products_updated
    BEFORE UPDATE ON products
    FOR EACH ROW EXECUTE FUNCTION trg_set_updated_at();

CREATE TRIGGER trg_orders_updated
    BEFORE UPDATE ON orders
    FOR EACH ROW EXECUTE FUNCTION trg_set_updated_at();

-- Auto-calculate order item total
CREATE OR REPLACE FUNCTION trg_calc_item_total()
RETURNS TRIGGER AS $$
BEGIN
    NEW.total = (NEW.quantity * NEW.unit_price) - NEW.discount;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_order_items_total
    BEFORE INSERT OR UPDATE ON order_items
    FOR EACH ROW EXECUTE FUNCTION trg_calc_item_total();

-- Update product search TSV
CREATE OR REPLACE FUNCTION trg_update_product_search()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO product_search (product_id, tsv)
    VALUES (
        NEW.id,
        setweight(to_tsvector('english', COALESCE(NEW.name, '')), 'A') ||
        setweight(to_tsvector('english', COALESCE(NEW.description, '')), 'B')
    )
    ON CONFLICT (product_id) DO UPDATE SET
        tsv = EXCLUDED.tsv;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_product_search_sync
    AFTER INSERT OR UPDATE ON products
    FOR EACH ROW EXECUTE FUNCTION trg_update_product_search();

-- ============================================================================
--  GRANT PERMISSIONS
-- ============================================================================
GRANT ALL ON ALL TABLES IN SCHEMA public TO pgwatch;

GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO pgwatch;