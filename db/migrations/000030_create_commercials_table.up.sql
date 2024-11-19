CREATE TABLE IF NOT EXISTS commercials (
    id CHAR(26) PRIMARY KEY,
    user_id CHAR(26) NOT NULL,
    city_id CHAR(26) NOT NULL,
    service_id CHAR(26) NOT NULL,
    name VARCHAR(255) NOT NULL,
    address TEXT,
    phone_number VARCHAR(20),
    phone_number_verified_at TIMESTAMPTZ,
    business_license VARCHAR(255),
    image_filename VARCHAR(255),
    image_url TEXT,
    about TEXT,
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
    FOREIGN KEY (service_id) REFERENCES commercial_services (id)
);



