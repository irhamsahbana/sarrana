CREATE TABLE IF NOT EXISTS products(
    id BIGINT,
    ulid CHAR(26) UNIQUE NOT NULL,
    user_id BIGINT NOT NULL,
    part_number VARCHAR(255) NOT NULL,
    manufacturer VARCHAR(255) NOT NULL,
    supplier VARCHAR(255) DEFAULT 'Venatronics',
    description TEXT NOT NULL,
    available_quantity BIGINT DEFAULT 0,
    minimal_order_quantity BIGINT DEFAULT 0,
    price DECIMAL(19, 4) DEFAULT 0.0000,
    date_code VARCHAR(100) NOT NULL,
    packaging VARCHAR(100) NOT NULL,
    slug_part_number VARCHAR(255) NOT NULL,
    slug_product VARCHAR(255) UNIQUE NOT NULL,
    note TEXT,
    datasheet_path VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

ALTER TABLE products
ADD COLUMN keyword_tsvector tsvector GENERATED ALWAYS AS (to_tsvector('english', part_number || ' ' || manufacturer || ' ' || description )) STORED;

CREATE INDEX products_keyword_tsvector_idx ON products USING GIN (keyword_tsvector);