BEGIN;


ALTER TABLE vehicle_brands
	DROP COLUMN IF EXISTS default_name;

ALTER TABLE vehicle_models
	DROP COLUMN IF EXISTS default_name;

DROP TYPE vehicle_default_name;

COMMIT;

