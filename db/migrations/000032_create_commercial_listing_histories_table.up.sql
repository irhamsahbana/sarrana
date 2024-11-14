CREATE TABLE IF NOT EXISTS commercial_listing_histories (
    id CHAR(26) PRIMARY KEY,
    listing_id CHAR(26) NOT NULL,
    status VARCHAR(50) NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (listing_id) REFERENCES commercial_listings (id)
);