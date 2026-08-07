BEGIN;

ALTER TABLE vehicle_groups DROP COLUMN IF EXISTS brand_default_name;
ALTER TABLE vehicle_groups DROP COLUMN IF EXISTS model_default_name;

COMMIT;

