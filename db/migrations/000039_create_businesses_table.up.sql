CREATE TABLE IF NOT EXISTS businesses (
    id CHAR(26) PRIMARY KEY,
    user_id CHAR(26) NOT NULL,
    city_id CHAR(26) NOT NULL,
    service_id CHAR(26),
    name VARCHAR(255) NOT NULL,
    address TEXT,
    phone_number VARCHAR(20),
    phone_number_verified_at TIMESTAMPTZ,
    image_filename VARCHAR(255),
    image_url TEXT,
    document_filename VARCHAR(255),
    document_url TEXT,
    license_filename VARCHAR(255),
    license_url TEXT,
    about TEXT,
    acceptance_status VARCHAR(255) DEFAULT 'approved', -- approved, in_review
    rating DECIMAL(3, 2),
    total_reviews INT DEFAULT 0,
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    coordinates GEOGRAPHY GENERATED ALWAYS AS (
        ST_GeographyFromText(
            'SRID=4326;POINT(' || longitude || ' ' || latitude || ')'
        )
    ) STORED,
    credits INT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,

    FOREIGN KEY (user_id) REFERENCES users (id),
    FOREIGN KEY (city_id) REFERENCES cities (id),
    FOREIGN KEY (service_id) REFERENCES business_services (id)
);

