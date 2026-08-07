BEGIN;

CREATE TYPE vehicle_default_name AS ENUM ('rus', 'lat');

ALTER TABLE vehicle_brands
	ADD COLUMN default_name vehicle_default_name NOT NULL DEFAULT 'lat';

ALTER TABLE vehicle_models
	ADD COLUMN default_name vehicle_default_name NOT NULL DEFAULT 'lat';

COMMIT;
