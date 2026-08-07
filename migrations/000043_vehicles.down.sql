BEGIN;

ALTER TABLE vehicle_groups DROP COLUMN IF EXISTS marketplace_fields;
ALTER TABLE vehicles ADD COLUMN IF NOT EXISTS marketplace_fields jsonb;

COMMIT;

