CREATE TABLE IF NOT EXISTS tags (
    id CHAR(26) PRIMARY KEY,
    parent_id CHAR(26),
    title VARCHAR(255) NOT NULL,

    FOREIGN KEY (parent_id) REFERENCES tags(id)
);