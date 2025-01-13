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
    image_url TEXT,
    image_filename TEXT,
    acceptance_status VARCHAR(255) DEFAULT 'created', -- created, awaiting_approval, published, rejected
    interest_counter BIGINT DEFAULT 0,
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