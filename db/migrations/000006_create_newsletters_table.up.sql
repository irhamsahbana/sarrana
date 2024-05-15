CREATE TABLE IF NOT EXISTS newsletters(
  id SERIAL PRIMARY KEY,
  user_id BIGINT,
  subject VARCHAR(255) NOT NULL default '',
  body TEXT NOT NULL default '',
  img_filename TEXT,
  img_path TEXT,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
  deleted_at TIMESTAMP WITH TIME ZONE,
  FOREIGN KEY (user_id) REFERENCES users(id)
);

ALTER TABLE newsletters
ADD COLUMN keyword_tsvector tsvector GENERATED ALWAYS AS (to_tsvector('english', subject || ' ' || body )) STORED;

CREATE INDEX newsletters_keyword_tsvector_idx ON newsletters USING GIN (keyword_tsvector);