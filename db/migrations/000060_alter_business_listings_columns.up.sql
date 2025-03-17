ALTER TABLE business_listings
ADD COLUMN keyword_tsvector tsvector GENERATED ALWAYS AS (
   to_tsvector('english', title || ' ' || description)
) STORED;

CREATE INDEX business_listings_keyword_tsvector_idx ON business_listings USING GIN (keyword_tsvector);