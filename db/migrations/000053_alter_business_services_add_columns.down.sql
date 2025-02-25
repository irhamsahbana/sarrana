BEGIN;

ALTER TABLE business_services DROP COLUMN IF EXISTS deleted_at;

COMMIT;