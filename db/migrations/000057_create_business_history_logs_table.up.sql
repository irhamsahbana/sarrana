CREATE TABLE IF NOT EXISTS business_history_logs (
    id CHAR(26) PRIMARY KEY,
    tracking_id CHAR(26),
    business_id CHAR(26),
    listing_id CHAR(26) NOT NULL,
    action VARCHAR(255) NOT NULL,
    weight DECIMAL(10, 2) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    calculated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (listing_id) REFERENCES business_listings(id),
    FOREIGN KEY (business_id) REFERENCES businesses(id)
);