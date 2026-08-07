BEGIN;

CREATE TEMP TABLE _vehicle_models_import (
	id integer PRIMARY KEY,
	auto_make_id integer,
	name text NOT NULL,
	name_variants text,
	popularity_type_id integer,
	vehicle_type_id integer
);

\copy _vehicle_models_import(id, auto_make_id, name, name_variants, popularity_type_id, vehicle_type_id) FROM '/tmp/vehicle_models.csv' WITH (FORMAT csv, HEADER true);

-- Check that all referenced vehicle brands already exist.
-- auto_make_id from source becomes vehicle_brand_id in destination.
DO $$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM _vehicle_models_import AS i
		WHERE
			i.auto_make_id IS NOT NULL
			AND NOT EXISTS (
				SELECT 1
				FROM public.vehicle_brands AS vb
				WHERE vb.id = i.auto_make_id
			)
	) THEN
		RAISE EXCEPTION 'Some auto_make_id values do not exist in public.vehicle_brands';
	END IF;
END $$;

-- Check that all referenced popularity types already exist.
DO $$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM _vehicle_models_import AS i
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

-- Check that all referenced vehicle types already exist.
DO $$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM _vehicle_models_import AS i
		WHERE
			i.vehicle_type_id IS NOT NULL
			AND NOT EXISTS (
				SELECT 1
				FROM public.vehicle_types AS vt
				WHERE vt.id = i.vehicle_type_id
			)
	) THEN
		RAISE EXCEPTION 'Some vehicle_type_id values do not exist in public.vehicle_types';
	END IF;
END $$;

-- Check possible conflict with existing unique index:
-- UNIQUE (vehicle_brand_id, lower(name)).
-- This prevents failure where the same model already exists under the same brand with another id.
DO $$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM _vehicle_models_import AS i
		JOIN public.vehicle_models AS vm
			ON vm.vehicle_brand_id IS NOT DISTINCT FROM i.auto_make_id
			AND lower(vm.name) = lower(i.name)
			AND vm.id <> i.id
	) THEN
		RAISE EXCEPTION 'Some vehicle_models already exist with the same vehicle_brand_id and lower(name), but different id';
	END IF;
END $$;

INSERT INTO public.vehicle_models (
	id,
	vehicle_brand_id,
	name,
	name_variants,
	popularity_type_id,
	vehicle_type_id,
	is_active,
	created_at,
	updated_at
)
SELECT
	id,
	auto_make_id AS vehicle_brand_id,
	name,
	name_variants,
	popularity_type_id,
	vehicle_type_id,
	true AS is_active,
	now() AS created_at,
	now() AS updated_at
FROM _vehicle_models_import
ON CONFLICT (id) DO UPDATE SET
	vehicle_brand_id = EXCLUDED.vehicle_brand_id,
	name = EXCLUDED.name,
	name_variants = EXCLUDED.name_variants,
	popularity_type_id = EXCLUDED.popularity_type_id,
	vehicle_type_id = EXCLUDED.vehicle_type_id,
	updated_at = now();

SELECT setval(
	pg_get_serial_sequence('public.vehicle_models', 'id'),
	COALESCE((SELECT MAX(id) FROM public.vehicle_models), 1),
	true
);

COMMIT;
