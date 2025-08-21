DROP INDEX IF EXISTS business_listings_keyword_tsvector_idx;

ALTER TABLE business_listings
DROP COLUMN keyword_tsvector;