CREATE TABLE IF NOT EXISTS commercial_user_interests (
    listing_id CHAR(26),
    user_id CHAR(26) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (listing_id, user_id),
    FOREIGN KEY (listing_id) REFERENCES commercial_listings (id),
    FOREIGN KEY (user_id) REFERENCES users (id)
);