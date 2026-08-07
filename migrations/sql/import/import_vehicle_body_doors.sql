BEGIN;

delete from vehicle_body_doors;

CREATE TEMP TABLE _vehicle_body_doors_import (
	id integer PRIMARY KEY,
	name text NOT NULL,
	name_full text
);

\copy _vehicle_body_doors_import(id, name, name_full) FROM '/tmp/vehicle_body_doors.csv' WITH (FORMAT csv, HEADER true);

-- Check duplicates inside imported CSV by lower(name).
DO $$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM _vehicle_body_doors_import
		GROUP BY lower(name)
		HAVING COUNT(*) > 1
	) THEN
		RAISE EXCEPTION 'CSV contains duplicate vehicle body door names by lower(name)';
	END IF;
END $$;

-- Check possible conflict with existing unique index lower(name).
-- This prevents failure where the same door name already exists with another id.
DO $$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM _vehicle_body_doors_import AS i
		JOIN public.vehicle_body_doors AS vbd
			ON lower(vbd.name) = lower(i.name)
			AND vbd.id <> i.id
	) THEN
		RAISE EXCEPTION 'Some vehicle_body_doors already exist with the same lower(name), but different id';
	END IF;
END $$;

INSERT INTO public.vehicle_body_doors (
	id,
	name,
	name_full
)
SELECT
	id,
	name,
	name_full
FROM _vehicle_body_doors_import
ON CONFLICT (id) DO UPDATE SET
	name = EXCLUDED.name,
	name_full = EXCLUDED.name_full;

SELECT setval(
	pg_get_serial_sequence('public.vehicle_body_doors', 'id'),
	COALESCE((SELECT MAX(id) FROM public.vehicle_body_doors), 1),
	true
);

COMMIT;
