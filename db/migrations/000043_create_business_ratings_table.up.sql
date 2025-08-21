CREATE TABLE IF NOT EXISTS business_ratings (
    business_id CHAR(26) NOT NULL,
    user_id CHAR(26) NOT NULL,
    rating DECIMAL(3, 2) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (business_id, user_id),
    FOREIGN KEY (business_id) REFERENCES businesses (id),
    FOREIGN KEY (user_id) REFERENCES users (id)
);