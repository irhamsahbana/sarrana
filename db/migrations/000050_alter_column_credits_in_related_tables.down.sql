BEGIN;

ALTER TABLE business_plans
ALTER COLUMN credits TYPE INT USING credits::INT,
ALTER COLUMN credits SET DEFAULT 0;

ALTER TABLE businesses
ALTER COLUMN credits TYPE INT USING credits::INT,
ALTER COLUMN credits SET DEFAULT 0;

ALTER TABLE business_credits_logs
ALTER COLUMN credits TYPE INT USING credits::INT,
ALTER COLUMN credits SET DEFAULT 0;

ALTER TABLE payments
ALTER COLUMN credits TYPE INT USING credits::INT;

ALTER TABLE business_boosters
ALTER COLUMN credits TYPE INT USING credits::INT;

COMMIT;

