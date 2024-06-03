CREATE TABLE IF NOT EXISTS crowners_event_listings (
  id CHAR(26) PRIMARY KEY,
  crowner_id CHAR(26) NOT NULL,
  user_id CHAR(26) NOT NULL,
  community_id CHAR(26),
  timezone_id CHAR(26) NOT NULL,
  listing_type SMALLINT NOT NULL,
  rsvp_counter INT NOT NULL DEFAULT 0,
  price DECIMAL(19, 4) NOT NULL DEFAULT 0,

  FOREIGN KEY (crowner_id) REFERENCES crowners(id),
  FOREIGN KEY (user_id) REFERENCES users(id),
  FOREIGN KEY (community_id) REFERENCES crowners_community_listings(id),
  FOREIGN KEY (timezone_id) REFERENCES timezones(id)
);

COMMENT ON COLUMN crowners.listing_type IS '1: Events, 2: Communities, 3: Community Tutors';
COMMENT ON COLUMN crowners.acceptance_status IS '1: Idle, 2: Accepted, 3: Rejected';