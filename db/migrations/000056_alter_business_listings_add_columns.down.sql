BEGIN;

ALTER TABLE business_listings
DROP COLUMN IF EXISTS expiring_monitoring_at;

COMMIT;

