CREATE TABLE IF NOT EXISTS product_order (
    id VARCHAR(64) PRIMARY KEY,
    customer_id VARCHAR(64) NOT NULL,
    product VARCHAR(255) NOT NULL,
    href TEXT,
    at_type VARCHAR(100),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_product_order_customer_id ON product_order(customer_id);
