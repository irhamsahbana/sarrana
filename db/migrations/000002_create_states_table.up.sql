CREATE TABLE IF NOT EXISTS states (
    old_id INTEGER UNIQUE NOT NULL, -- This is the old id from the previous database
    old_country_id INTEGER NOT NULL, -- This is the old country id from the previous database

    id CHAR(26) PRIMARY KEY,
    country_id CHAR(26) NOT NULL, -- country_id CHAR(26) NOT NULL,
    name VARCHAR(255) NOT NULL,
    country_code CHAR(2) NOT NULL,
    fips_code VARCHAR(255),
    iso2 VARCHAR(255),
    type VARCHAR(191),
    latitude DECIMAL(10,8),
    longitude DECIMAL(11,8),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    flag BOOLEAN NOT NULL DEFAULT TRUE,
    wiki_data_id VARCHAR(255),

    FOREIGN KEY (old_country_id) REFERENCES countries(old_id),
    FOREIGN KEY (country_id) REFERENCES countries(id)
);
