-- Active: 1735859484833@@dev-database.crowner.ca@25050@devcrowner
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE IF NOT EXISTS business_listings (
    id CHAR(26) PRIMARY KEY,
    business_id CHAR(26) NOT NULL,
    city_id CHAR(26) NOT NULL,
    title VARCHAR(255) NOT NULL,
    price DECIMAL(19, 4) NOT NULL DEFAULT 0,
    payment_type VARCHAR(255) NOT NULL, -- per_session, per_hour, starting_price
    description TEXT,
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    coordinates GEOGRAPHY GENERATED ALWAYS AS (
        ST_GeographyFromText(
            'SRID=4326;POINT(' || longitude || ' ' || latitude || ')'
        )
    ) STORED,
    embedding VECTOR(1536),
    image_url TEXT,
    image_filename TEXT,
    acceptance_status VARCHAR(255) DEFAULT 'created', -- created, awaiting_approval, published, rejected
    interest_counter BIGINT DEFAULT 0,
    color_hexadecimal VARCHAR(255),
    duration INT,
    hashtags VARCHAR(255)[] NOT NULL DEFAULT '{}',
    start_date TIMESTAMP WITH TIME ZONE,
    end_date TIMESTAMP WITH TIME ZONE,
    is_edited BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,

    FOREIGN KEY (business_id) REFERENCES businesses (id),
    FOREIGN KEY (city_id) REFERENCES cities (id)
);

-- add column to business_listings table for color_hexadecimal
ALTER TABLE business_listings ADD COLUMN color_hexadecimal VARCHAR(255);

CREATE INDEX business_listings_coordinates_idx ON business_listings USING GIST (coordinates);
CREATE INDEX business_listings_embedding_idx ON business_listings USING ivfflat(embedding) WITH (lists=100);