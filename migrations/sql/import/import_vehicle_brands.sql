BEGIN;

CREATE TEMP TABLE _vehicle_brands_import (
	id integer PRIMARY KEY,
	name text NOT NULL,
	name_variants text,
	popularity_type_id integer
);

\copy _vehicle_brands_import(id, name, name_variants, popularity_type_id) FROM '/tmp/vehicle_brands.csv' WITH (FORMAT csv, HEADER true);

-- Check that all referenced popularity types already exist.
DO $$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM _vehicle_brands_import AS i
		WHERE
			i.popularity_type_id IS NOT NULL
			AND NOT EXISTS (
				SELECT 1
				FROM public.popularity_types AS pt
				WHERE pt.id = i.popularity_type_id
			)
	) THEN
		RAISE EXCEPTION 'Some popularity_type_id values do not exist in public.popularity_types';
	END IF;
END $$;

-- Check possible conflict with existing unique index lower(name).
-- This prevents a hidden failure where same brand name exists with another id.
DO $$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM _vehicle_brands_import AS i
		JOIN public.vehicle_brands AS vb
			ON lower(vb.name) = lower(i.name)
			AND vb.id <> i.id
	) THEN
		RAISE EXCEPTION 'Some vehicle_brands already exist with the same lower(name) but different id';
	END IF;
END $$;

INSERT INTO public.vehicle_brands (
	id,
	name,
	name_variants,
	popularity_type_id,
	country_code,
	is_active,
	created_at,
	updated_at
)
SELECT
	id,
	name,
	name_variants,
	popularity_type_id,
	NULL AS country_code,
	true AS is_active,
	now() AS created_at,
	now() AS updated_at
FROM _vehicle_brands_import
ON CONFLICT (id) DO UPDATE SET
	name = EXCLUDED.name,
	name_variants = EXCLUDED.name_variants,
	popularity_type_id = EXCLUDED.popularity_type_id,
	updated_at = now();

SELECT setval(
	pg_get_serial_sequence('public.vehicle_brands', 'id'),
	COALESCE((SELECT MAX(id) FROM public.vehicle_brands), 1),
	true
);

COMMIT;
