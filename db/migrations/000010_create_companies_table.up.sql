CREATE TABLE IF NOT EXISTS companies(
    id SERIAL PRIMARY KEY,
    ulid CHAR(26) UNIQUE,
    user_id BIGINT,
    name VARCHAR(255),
    address TEXT,
    country VARCHAR(255),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);