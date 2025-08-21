CREATE TABLE IF NOT EXISTS crowners (
  id CHAR(26) PRIMARY KEY,
  city_id CHAR(26) NOT NULL,
  user_id CHAR(26) NOT NULL,
  listing_type SMALLINT NOT NULL,
  title VARCHAR(255) NOT NULL,
  slug TEXT NOT NULL,
  address VARCHAR(255) NOT NULL,
  latitude DECIMAL(10,8) NOT NULL,
  longitude DECIMAL(11,8) NOT NULL,
  about TEXT NOT NULL,
  acceptance_status SMALLINT NOT NULL DEFAULT 1,
  is_visible BOOLEAN NOT NULL DEFAULT FALSE,
  image_url TEXT,
  image_filename TEXT,
  interest_counter INT NOT NULL DEFAULT 0,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
  deleted_at TIMESTAMP WITH TIME ZONE,

  FOREIGN KEY (city_id) REFERENCES cities(id),
  FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE EXTENSION IF NOT EXISTS postgis;

ALTER TABLE crowners
ADD COLUMN coordinates geography GENERATED ALWAYS AS (
    ST_GeographyFromText(
        'SRID=4326;POINT(' || longitude || ' ' || latitude || ')'
    )
) STORED;

CREATE INDEX idx_crowners_coordinates
ON crowners
USING GIST (coordinates);

COMMENT ON COLUMN crowners.listing_type IS '1: Events, 2: Communities, 3: Community Tutors';
COMMENT ON COLUMN crowners.acceptance_status IS '1: Idle, 2: Accepted, 3: Rejected';