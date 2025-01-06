CREATE TABLE IF NOT EXISTS business_listing_tags (
    listing_id CHAR(26) NOT NULL,
    tag_id CHAR(26) NOT NULL,

    UNIQUE (listing_id, tag_id),
    FOREIGN KEY (listing_id) REFERENCES business_listings (id) ON DELETE CASCADE,
    FOREIGN KEY (tag_id) REFERENCES tags (id) ON DELETE CASCADE
);