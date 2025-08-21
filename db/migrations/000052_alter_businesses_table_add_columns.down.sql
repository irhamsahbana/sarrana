BEGIN;

ALTER TABLE businesses
DROP COLUMN IF EXISTS business_number;

COMMIT;