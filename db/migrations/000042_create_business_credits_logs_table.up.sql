CREATE TABLE IF NOT EXISTS business_credits_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    business_id CHAR(26) NOT NULL,
    credits INT,
    notes VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (business_id) REFERENCES businesses (id)
);