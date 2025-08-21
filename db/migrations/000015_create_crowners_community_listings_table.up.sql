CREATE TABLE IF NOT EXISTS crowners_community_listings (
  id CHAR(26) PRIMARY KEY,
  crowner_id CHAR(26) NOT NULL,
  follower_counter INT DEFAULT 0 NOT NULL,
  FOREIGN KEY (crowner_id) REFERENCES crowners(id) ON DELETE CASCADE
);

