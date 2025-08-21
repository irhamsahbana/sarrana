CREATE TABLE IF NOT EXISTS group_messages (
    id CHAR(26) PRIMARY KEY NOT NULL,
    crowner_id CHAR(26) NOT NULL,
    sender_user_id CHAR(26) NOT NULL,
    message TEXT DEFAULT '' NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,

    FOREIGN KEY (crowner_id) REFERENCES crowners(id) ON DELETE CASCADE,
    FOREIGN KEY (sender_user_id) REFERENCES users(id)
);