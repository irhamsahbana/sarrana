CREATE TABLE IF NOT EXISTS business_preferences (
    business_id CHAR(26) PRIMARY KEY,
    embedding VECTOR(1024),

    FOREIGN KEY (business_id) REFERENCES businesses (id)
);