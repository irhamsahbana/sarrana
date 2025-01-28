CREATE TABLE IF NOT EXISTS direct_conversations (
    id CHAR(26) PRIMARY KEY,
    user_1_id CHAR(26),
    user_2_id CHAR(26),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (user_1_id) REFERENCES users (id) ON DELETE SET NULL,
    FOREIGN KEY (user_2_id) REFERENCES users (id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS direct_conversation_messages (
    id CHAR(26) PRIMARY KEY,
    conversation_id CHAR(26) NOT NULL,
    sender_id CHAR(26),
    message TEXT NOT NULL,
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE,

    FOREIGN KEY (conversation_id) REFERENCES direct_conversations (id) ON DELETE CASCADE,
    FOREIGN KEY (sender_id) REFERENCES users (id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS direct_conversation_unread_messages (
    id CHAR(26) PRIMARY KEY,
    conversation_id CHAR(26) NOT NULL,
    user_id CHAR(26),
    unread_count INT NOT NULL DEFAULT 0,

    FOREIGN KEY (conversation_id) REFERENCES direct_conversations (id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE SET NULL
);