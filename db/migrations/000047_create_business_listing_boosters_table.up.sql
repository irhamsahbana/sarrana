CREATE TABLE IF NOT EXISTS business_listing_boosters (
    listing_id CHAR(26),
    booster_id CHAR(26),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    PRIMARY KEY (listing_id, booster_id),
    FOREIGN KEY (listing_id) REFERENCES business_listings(id) ON DELETE CASCADE,
    FOREIGN KEY (booster_id) REFERENCES business_boosters(id) ON DELETE CASCADE
);