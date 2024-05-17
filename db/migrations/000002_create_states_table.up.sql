CREATE TABLE IF NOT EXISTS states (
    id CHAR(26) PRIMARY KEY,
    country_id CHAR(26) NOT NULL,
    name VARCHAR(255) NOT NULL,

    FOREIGN KEY (country_id) REFERENCES countries(id)
);