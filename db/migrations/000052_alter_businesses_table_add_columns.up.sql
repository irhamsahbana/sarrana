-- Active: 1735859484833@@dev-database.crowner.ca@25050@devcrowner
BEGIN;

ALTER TABLE businesses
ADD COLUMN IF NOT EXISTS business_number VARCHAR(255);

COMMIT;