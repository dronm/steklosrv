BEGIN;

ALTER TABLE vehicle_groups ADD COLUMN IF NOT EXISTS brand_default_name vehicle_default_name NOT NULL DEFAULT 'lat';
ALTER TABLE vehicle_groups ADD COLUMN IF NOT EXISTS model_default_name vehicle_default_name NOT NULL DEFAULT 'lat';

COMMIT;

