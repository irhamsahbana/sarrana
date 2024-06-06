CREATE TABLE IF NOT EXISTS crowners_users_interests (
  id CHAR(26) PRIMARY KEY,
  user_id CHAR(26) NOT NULL,
  crowner_id CHAR(26) NOT NULL,

  UNIQUE (user_id, crowner_id),
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  FOREIGN KEY (crowner_id) REFERENCES crowners(id) ON DELETE CASCADE
);

