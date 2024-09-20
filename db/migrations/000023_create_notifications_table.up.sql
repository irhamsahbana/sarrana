CREATE TABLE IF NOT EXISTS notifications (
    id CHAR(26) PRIMARY KEY,
    notifier_user_id CHAR(26),
    notified_user_id CHAR(26),
    entity_id CHAR(26),
    entity_type VARCHAR(255) NOT NULL,
    entity_sub_type VARCHAR(255),
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    link TEXT,
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (notifier_user_id) REFERENCES users(id),
    FOREIGN KEY (notified_user_id) REFERENCES users(id)
);