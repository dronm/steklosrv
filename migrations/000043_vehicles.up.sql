BEGIN;

ALTER TABLE vehicle_groups ADD COLUMN IF NOT EXISTS marketplace_fields jsonb;
ALTER TABLE vehicles DROP COLUMN IF EXISTS marketplace_fields;

COMMIT;
