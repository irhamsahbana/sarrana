CREATE TABLE IF NOT EXISTS crowners_community_followers (
  id CHAR(26) PRIMARY KEY,
  user_id CHAR(26) NOT NULL,
  community_id CHAR(26) NOT NULL,

  UNIQUE (user_id, community_id),
  FOREIGN KEY (user_id) REFERENCES users(id),
  FOREIGN KEY (community_id) REFERENCES crowners(id) ON DELETE CASCADE
);