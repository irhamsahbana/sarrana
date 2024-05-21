CREATE TABLE IF NOT EXISTS crowners_users_events_interests (
  id CHAR(26) PRIMARY KEY,
  user_id CHAR(26) NOT NULL,
  event_id CHAR(26) NOT NULL,

  FOREIGN KEY (user_id) REFERENCES users(id),
  FOREIGN KEY (event_id) REFERENCES crowners_event_listings(id)
);