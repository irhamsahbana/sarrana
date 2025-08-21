CREATE TABLE IF NOT EXISTS commercial_payment_items (
    id CHAR(26) PRIMARY KEY,
    payment_id CHAR(26) NOT NULL,
    name VARCHAR(255) NOT NULL,
    qty INT NOT NULL,
    per_item_amount DECIMAL(19, 4) NOT NULL,
    total_amount DECIMAL(19, 4) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (payment_id) REFERENCES commercial_payments(id) ON DELETE CASCADE
);