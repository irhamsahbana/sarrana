CREATE TABLE IF NOT EXISTS business_history_logs (
    id CHAR(26) PRIMARY KEY,
    listing_id CHAR(26),
    ip_address VARCHAR(45) NOT NULL,
    action VARCHAR(255) NOT NULL,
    weight INT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    calculated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (listing_id) REFERENCES business_listings(id)
);