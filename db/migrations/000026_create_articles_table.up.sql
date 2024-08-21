CREATE TABLE IF NOT EXISTS articles (
    id CHAR(26) PRIMARY KEY,
    article_category_id CHAR(26) NOT NULL,
    user_id CHAR(26) NOT NULL,
    title VARCHAR(255) NOT NULL,
    body TEXT NOT NULL,
    image_filename VARCHAR(255),
    image_url VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP WITH TIME ZONE,

    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (article_category_id) REFERENCES article_categories(id)
);