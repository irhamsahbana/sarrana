CREATE TABLE IF NOT EXISTS business_listing_user_interests (
    id CHAR(26) PRIMARY KEY NOT NULL,
    listing_id CHAR(26) NOT NULL,
    business_id CHAR(26) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (listing_id) REFERENCES business_listings(id) ON DELETE CASCADE,
    FOREIGN KEY (business_id) REFERENCES businesses(id) ON DELETE CASCADE
);