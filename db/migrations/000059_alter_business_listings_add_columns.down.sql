BEGIN;

ALTER TABLE business_listings
DROP COLUMN IF EXISTS click_counter,
DROP COLUMN IF EXISTS message_counter,
DROP COLUMN IF EXISTS comment_counter;

COMMIT;