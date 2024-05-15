CREATE TABLE IF NOT EXISTS role_user(
    role_id BIGINT,
    user_id BIGINT,
    PRIMARY KEY (role_id, user_id),
    FOREIGN KEY (role_id) REFERENCES roles(id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);