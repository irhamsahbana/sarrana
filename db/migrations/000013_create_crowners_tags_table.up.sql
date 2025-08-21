CREATE TABLE IF NOT EXISTS crowners_tags (
  id CHAR(26) PRIMARY KEY,
  crowner_id CHAR(26) NOT NULL,
  tag_id CHAR(26) NOT NULL,

  UNIQUE (crowner_id, tag_id),
  FOREIGN KEY (crowner_id) REFERENCES crowners(id) ON DELETE CASCADE,
  FOREIGN KEY (tag_id) REFERENCES tags(id)
);

