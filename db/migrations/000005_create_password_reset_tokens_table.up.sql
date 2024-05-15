CREATE TABLE IF NOT EXISTS password_reset_tokens(
    id SERIAL PRIMARY KEY,
    user_id BIGINT,
    token VARCHAR(255),
    expiration_date TIMESTAMP WITH TIME ZONE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);