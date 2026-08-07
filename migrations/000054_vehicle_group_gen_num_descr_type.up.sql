BEGIN;

DO $$
BEGIN
	CREATE TYPE vehicle_generation_num_descr_type AS ENUM ('arab', 'rome');
EXCEPTION WHEN duplicate_object THEN
	NULL;
END;
$$;

ALTER TABLE vehicle_groups ADD COLUMN generation_num_descr_type vehicle_generation_num_descr_type NOT NULL DEFAULT 'arab';

COMMIT;
