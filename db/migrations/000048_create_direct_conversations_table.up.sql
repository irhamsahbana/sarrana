CREATE TABLE IF NOT EXISTS direct_conversations (
    id CHAR(26) PRIMARY KEY,
    first_party_id CHAR(26),
    second_party_id CHAR(26),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (first_party_id) REFERENCES businesses (id) ON DELETE SET NULL,
    FOREIGN KEY (second_party_id) REFERENCES businesses (id) ON DELETE SET NULL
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
    FOREIGN KEY (sender_id) REFERENCES businesses (id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS direct_conversation_unread_messages (
    id CHAR(26) PRIMARY KEY,
    conversation_id CHAR(26) NOT NULL,
    business_id CHAR(26),
    unread_count INT NOT NULL DEFAULT 0,

    FOREIGN KEY (conversation_id) REFERENCES direct_conversations (id) ON DELETE CASCADE,
    FOREIGN KEY (business_id) REFERENCES businesses (id) ON DELETE CASCADE
);