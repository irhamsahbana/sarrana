CREATE TABLE IF NOT EXISTS crowners_community_tutor_listings (
  id CHAR(26) PRIMARY KEY,
  crowner_id CHAR(26) NOT NULL,
  hourly_rate DECIMAL(19, 4) DEFAULT 0.0000 NOT NULL,
  interest_counter INT DEFAULT 0 NOT NULL,

  FOREIGN KEY (crowner_id) REFERENCES crowners(id) ON DELETE CASCADE
);

