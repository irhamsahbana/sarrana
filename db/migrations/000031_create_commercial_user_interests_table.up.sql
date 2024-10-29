CREATE TABLE IF NOT EXISTS commercial_user_interests (
    commercial_listings_id CHAR(26),
    user_id CHAR(26) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (commercial_listings_id, user_id),
    FOREIGN KEY (commercial_listings_id) REFERENCES commercial_listings (id),
    FOREIGN KEY (user_id) REFERENCES users (id)
);