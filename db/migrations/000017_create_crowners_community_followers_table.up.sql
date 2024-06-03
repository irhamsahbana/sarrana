CREATE TABLE IF NOT EXISTS crowners_community_followers (
  id CHAR(26) PRIMARY KEY,
  user_id CHAR(26) NOT NULL,
  community_id CHAR(26) NOT NULL,
  follower_counter INT DEFAULT 0 NOT NULL,

  FOREIGN KEY (user_id) REFERENCES users(id),
  FOREIGN KEY (community_id) REFERENCES crowners_community_listings(id)
);