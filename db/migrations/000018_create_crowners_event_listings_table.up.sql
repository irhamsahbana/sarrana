CREATE TABLE IF NOT EXISTS crowners_event_listings (
  id CHAR(26) PRIMARY KEY,
  crowner_id CHAR(26) NOT NULL,
  user_id CHAR(26) NOT NULL,
  community_id CHAR(26),
  timezone_id CHAR(26) NOT NULL,
  date_time TIMESTAMP NOT NULL,
  rsvp_counter INT NOT NULL DEFAULT 0,
  interest_counter INT NOT NULL DEFAULT 0,
  price DECIMAL(19, 4) NOT NULL DEFAULT 0,

  FOREIGN KEY (crowner_id) REFERENCES crowners(id),
  FOREIGN KEY (user_id) REFERENCES users(id),
  FOREIGN KEY (community_id) REFERENCES crowners_community_listings(id),
  FOREIGN KEY (timezone_id) REFERENCES timezones(id)
);