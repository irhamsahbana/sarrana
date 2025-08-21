CREATE TABLE IF NOT EXISTS payments (
    id CHAR(26) PRIMARY KEY,
    user_id CHAR(26) NOT NULL,
    listing_id CHAR(26),
    credits INT,
    amount DECIMAL(19, 4) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'unpaid', -- unpad, paid, expired
    payment_email VARCHAR(255),
    invoice_number VARCHAR(100),
    paid_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    FOREIGN KEY (user_id) REFERENCES users (id),
    FOREIGN KEY (listing_id) REFERENCES business_listings (id)
);