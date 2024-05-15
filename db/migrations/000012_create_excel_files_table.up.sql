DO $$
BEGIN
IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'status_enum') THEN
    CREATE TYPE status_enum AS ENUM (
        'processing', 'completed', 'failed'
    );
END IF;
END $$;

CREATE TABLE IF NOT EXISTS excel_files (
    id SERIAL PRIMARY KEY,
    user_id BIGINT,
    name VARCHAR(255),
    status status_enum DEFAULT 'processing',
    statistic TEXT DEFAULT '{"created": 0, "updated": 0, "deleted": 0, "total": 0}',
    excel_file_path TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    FOREIGN KEY (user_id) REFERENCES users(id)
);