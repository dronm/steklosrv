BEGIN;

CREATE TEMP TABLE _vehicle_bodies_import (
	import_row_num bigserial,
	id integer PRIMARY KEY,
	name text NOT NULL,
	auto_body_type_id integer,
	year_from integer,
	year_to integer,
	auto_model_generation_id integer,
	model text,
	auto_price_category_id integer,
	auto_body_size text,
	complexity_film_body integer,
	complexity_film_front integer,
	complexity_film_back integer,
	complexity_glass integer,
	auto_body_door_id integer,
	old_auto_body_type_id integer,
	auto_model_id integer
);

\copy _vehicle_bodies_import(id, name, auto_body_type_id, year_from, year_to, auto_model_generation_id, model, auto_price_category_id, auto_body_size, complexity_film_body, complexity_film_front, complexity_film_back, complexity_glass, auto_body_door_id, old_auto_body_type_id, auto_model_id) FROM '/tmp/vehicle_bodies.csv' WITH (FORMAT csv, HEADER true);

-- auto_body_type_id -> vehicle_body_type_id
DO $$
DECLARE
	bad_rows text;
	bad_count integer;
BEGIN
	SELECT COUNT(*)
	INTO bad_count
	FROM _vehicle_bodies_import AS i
	WHERE
		i.auto_body_type_id IS NOT NULL
		AND NOT EXISTS (
			SELECT 1
			FROM public.vehicle_body_types AS vbt
			WHERE vbt.id = i.auto_body_type_id
		);

	SELECT string_agg(
		format(
			'csv_line=%s, id=%s, name=%s, auto_body_type_id=%s',
			i.import_row_num + 1,
			i.id,
			i.name,
			i.auto_body_type_id
		),
		E'\n'
	)
	INTO bad_rows
	FROM (
		SELECT *
		FROM _vehicle_bodies_import AS i
		WHERE
			i.auto_body_type_id IS NOT NULL
			AND NOT EXISTS (
				SELECT 1
				FROM public.vehicle_body_types AS vbt
				WHERE vbt.id = i.auto_body_type_id
			)
		ORDER BY i.import_row_num
		LIMIT 20
	) AS i;

	IF bad_count > 0 THEN
		RAISE EXCEPTION USING MESSAGE =
			format(
				'Some auto_body_type_id values do not exist in public.vehicle_body_types. Total bad rows: %s. First bad rows:',
				bad_count
			) ||
			E'\n' ||
			bad_rows;
	END IF;
END $$;

-- auto_model_generation_id -> vehicle_model_generation_id
DO $$
DECLARE
	bad_rows text;
	bad_count integer;
BEGIN
	SELECT COUNT(*)
	INTO bad_count
	FROM _vehicle_bodies_import AS i
	WHERE
		i.auto_model_generation_id IS NOT NULL
		AND NOT EXISTS (
			SELECT 1
			FROM public.vehicle_model_generations AS vmg
			WHERE vmg.id = i.auto_model_generation_id
		);

	SELECT string_agg(
		format(
			'csv_line=%s, id=%s, name=%s, auto_model_generation_id=%s',
			i.import_row_num + 1,
			i.id,
			i.name,
			i.auto_model_generation_id
		),
		E'\n'
	)
	INTO bad_rows
	FROM (
		SELECT *
		FROM _vehicle_bodies_import AS i
		WHERE
			i.auto_model_generation_id IS NOT NULL
			AND NOT EXISTS (
				SELECT 1
				FROM public.vehicle_model_generations AS vmg
				WHERE vmg.id = i.auto_model_generation_id
			)
		ORDER BY i.import_row_num
		LIMIT 20
	) AS i;

	IF bad_count > 0 THEN
		RAISE EXCEPTION USING MESSAGE =
			format(
				'Some auto_model_generation_id values do not exist in public.vehicle_model_generations. Total bad rows: %s. First bad rows:',
				bad_count
			) ||
			E'\n' ||
			bad_rows;
	END IF;
END $$;

-- auto_price_category_id -> vehicle_price_category_id
DO $$
DECLARE
	bad_rows text;
	bad_count integer;
BEGIN
	SELECT COUNT(*)
	INTO bad_count
	FROM _vehicle_bodies_import AS i
	WHERE
		i.auto_price_category_id IS NOT NULL
		AND NOT EXISTS (
			SELECT 1
			FROM public.vehicle_price_categories AS vpc
			WHERE vpc.id = i.auto_price_category_id
		);

	SELECT string_agg(
		format(
			'csv_line=%s, id=%s, name=%s, auto_price_category_id=%s',
			i.import_row_num + 1,
			i.id,
			i.name,
			i.auto_price_category_id
		),
		E'\n'
	)
	INTO bad_rows
	FROM (
		SELECT *
		FROM _vehicle_bodies_import AS i
		WHERE
			i.auto_price_category_id IS NOT NULL
			AND NOT EXISTS (
				SELECT 1
				FROM public.vehicle_price_categories AS vpc
				WHERE vpc.id = i.auto_price_category_id
			)
		ORDER BY i.import_row_num
		LIMIT 20
	) AS i;

	IF bad_count > 0 THEN
		RAISE EXCEPTION USING MESSAGE =
			format(
				'Some auto_price_category_id values do not exist in public.vehicle_price_categories. Total bad rows: %s. First bad rows:',
				bad_count
			) ||
			E'\n' ||
			bad_rows;
	END IF;
END $$;

-- auto_body_door_id -> vehicle_body_door_id
DO $$
DECLARE
	bad_rows text;
	bad_count integer;
BEGIN
	SELECT COUNT(*)
	INTO bad_count
	FROM _vehicle_bodies_import AS i
	WHERE
		i.auto_body_door_id IS NOT NULL
		AND NOT EXISTS (
			SELECT 1
			FROM public.vehicle_body_doors AS vbd
			WHERE vbd.id = i.auto_body_door_id
		);

	SELECT string_agg(
		format(
			'csv_line=%s, id=%s, name=%s, auto_body_door_id=%s',
			i.import_row_num + 1,
			i.id,
			i.name,
			i.auto_body_door_id
		),
		E'\n'
	)
	INTO bad_rows
	FROM (
		SELECT *
		FROM _vehicle_bodies_import AS i
		WHERE
			i.auto_body_door_id IS NOT NULL
			AND NOT EXISTS (
				SELECT 1
				FROM public.vehicle_body_doors AS vbd
				WHERE vbd.id = i.auto_body_door_id
			)
		ORDER BY i.import_row_num
		LIMIT 20
	) AS i;

	IF bad_count > 0 THEN
		RAISE EXCEPTION USING MESSAGE =
			format(
				'Some auto_body_door_id values do not exist in public.vehicle_body_doors. Total bad rows: %s. First bad rows:',
				bad_count
			) ||
			E'\n' ||
			bad_rows;
	END IF;
END $$;

-- auto_model_id -> vehicle_model_id
DO $$
DECLARE
	bad_rows text;
	bad_count integer;
BEGIN
	SELECT COUNT(*)
	INTO bad_count
	FROM _vehicle_bodies_import AS i
	WHERE
		i.auto_model_id IS NOT NULL
		AND NOT EXISTS (
			SELECT 1
			FROM public.vehicle_models AS vm
			WHERE vm.id = i.auto_model_id
		);

	SELECT string_agg(
		format(
			'csv_line=%s, id=%s, name=%s, auto_model_id=%s',
			i.import_row_num + 1,
			i.id,
			i.name,
			i.auto_model_id
		),
		E'\n'
	)
	INTO bad_rows
	FROM (
		SELECT *
		FROM _vehicle_bodies_import AS i
		WHERE
			i.auto_model_id IS NOT NULL
			AND NOT EXISTS (
				SELECT 1
				FROM public.vehicle_models AS vm
				WHERE vm.id = i.auto_model_id
			)
		ORDER BY i.import_row_num
		LIMIT 20
	) AS i;

	IF bad_count > 0 THEN
		RAISE EXCEPTION USING MESSAGE =
			format(
				'Some auto_model_id values do not exist in public.vehicle_models. Total bad rows: %s. First bad rows:',
				bad_count
			) ||
			E'\n' ||
			bad_rows;
	END IF;
END $$;

-- Optional sanity check.
DO $$
DECLARE
	bad_rows text;
	bad_count integer;
BEGIN
	SELECT COUNT(*)
	INTO bad_count
	FROM _vehicle_bodies_import AS i
	WHERE
		i.year_from IS NOT NULL
		AND i.year_to IS NOT NULL
		AND i.year_to < i.year_from;

	SELECT string_agg(
		format(
			'csv_line=%s, id=%s, name=%s, year_from=%s, year_to=%s',
			i.import_row_num + 1,
			i.id,
			i.name,
			i.year_from,
			i.year_to
		),
		E'\n'
	)
	INTO bad_rows
	FROM (
		SELECT *
		FROM _vehicle_bodies_import AS i
		WHERE
			i.year_from IS NOT NULL
			AND i.year_to IS NOT NULL
			AND i.year_to < i.year_from
		ORDER BY i.import_row_num
		LIMIT 20
	) AS i;

	IF bad_count > 0 THEN
		RAISE EXCEPTION USING MESSAGE =
			format(
				'Some rows have year_to lower than year_from. Total bad rows: %s. First bad rows:',
				bad_count
			) ||
			E'\n' ||
			bad_rows;
	END IF;
END $$;

INSERT INTO public.vehicle_bodies (
	id,
	name,
	vehicle_body_type_id,
	year_from,
	year_to,
	vehicle_model_generation_id,
	model,
	vehicle_price_category_id,
	vehicle_body_door_id,
	vehicle_model_id
)
SELECT
	id,
	name,
	auto_body_type_id AS vehicle_body_type_id,
	year_from,
	year_to,
	auto_model_generation_id AS vehicle_model_generation_id,
	model,
	auto_price_category_id AS vehicle_price_category_id,
	auto_body_door_id AS vehicle_body_door_id,
	auto_model_id AS vehicle_model_id
FROM _vehicle_bodies_import
ON CONFLICT (id) DO UPDATE SET
	name = EXCLUDED.name,
	vehicle_body_type_id = EXCLUDED.vehicle_body_type_id,
	year_from = EXCLUDED.year_from,
	year_to = EXCLUDED.year_to,
	vehicle_model_generation_id = EXCLUDED.vehicle_model_generation_id,
	model = EXCLUDED.model,
	vehicle_price_category_id = EXCLUDED.vehicle_price_category_id,
	vehicle_body_door_id = EXCLUDED.vehicle_body_door_id,
	vehicle_model_id = EXCLUDED.vehicle_model_id;

SELECT setval(
	pg_get_serial_sequence('public.vehicle_bodies', 'id'),
	COALESCE((SELECT MAX(id) FROM public.vehicle_bodies), 1),
	true
);

COMMIT;
