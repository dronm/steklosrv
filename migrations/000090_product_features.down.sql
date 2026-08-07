BEGIN;
	ALTER TABLE products DROP COLUMN IF EXISTS features;
	ALTER TABLE products ADD COLUMN IF NOT EXISTS feature_codes text[];
COMMIT;

