BEGIN;

ALTER TABLE business_listings
ADD COLUMN IF NOT EXISTS service_id CHAR(26);

ALTER TABLE business_listings
ADD CONSTRAINT business_listings_service_id_fkey
FOREIGN KEY (service_id)
REFERENCES business_services (id);

COMMIT;