BEGIN;

CREATE TEMP TABLE _vehicle_body_types_import (
	id integer PRIMARY KEY,
	code text NOT NULL,
	name text NOT NULL
);

\copy _vehicle_body_types_import(id, code, name) FROM '/tmp/vehicle_body_types.csv' WITH (FORMAT csv, HEADER true);

DO $$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM _vehicle_body_types_import
		GROUP BY code
		HAVING COUNT(*) > 1
	) THEN
		RAISE EXCEPTION 'CSV contains duplicate vehicle body type codes';
	END IF;

	IF EXISTS (
		SELECT 1
		FROM _vehicle_body_types_import
		GROUP BY lower(name)
		HAVING COUNT(*) > 1
	) THEN
		RAISE EXCEPTION 'CSV contains duplicate vehicle body type names by lower(name)';
	END IF;
END;
$$;

DO $$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM _vehicle_body_types_import AS i
		JOIN public.vehicle_body_types AS vbt
			ON vbt.code = i.code
			AND vbt.id <> i.id
	) THEN
		RAISE EXCEPTION 'Some vehicle_body_types already exist with the same code, but different id';
	END IF;

	IF EXISTS (
		SELECT 1
		FROM _vehicle_body_types_import AS i
		JOIN public.vehicle_body_types AS vbt
			ON lower(vbt.name) = lower(i.name)
			AND vbt.id <> i.id
	) THEN
		RAISE EXCEPTION 'Some vehicle_body_types already exist with the same lower(name), but different id';
	END IF;
END;
$$;

INSERT INTO public.vehicle_body_types (
	id,
	code,
	name,
	is_active,
	created_at,
	updated_at
)
SELECT
	id,
	code,
	name,
	true AS is_active,
	now() AS created_at,
	now() AS updated_at
FROM _vehicle_body_types_import
ON CONFLICT (id) DO UPDATE SET
	code = EXCLUDED.code,
	name = EXCLUDED.name,
	updated_at = now();

SELECT setval(
	pg_get_serial_sequence('public.vehicle_body_types', 'id'),
	COALESCE((SELECT MAX(id) FROM public.vehicle_body_types), 1),
	true
);

COMMIT;
