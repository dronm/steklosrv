BEGIN;

CREATE TEMP TABLE _vehicle_model_generations_import (
	import_row_num bigserial,
	id integer PRIMARY KEY,
	auto_model_id integer,
	generation_num text NOT NULL,
	prod_index text,
	year_from integer,
	year_to integer
);

\copy _vehicle_model_generations_import(id, auto_model_id, generation_num, prod_index, year_from, year_to) FROM '/tmp/vehicle_model_generations.csv' WITH (FORMAT csv, HEADER true);

-- Check that all referenced vehicle models already exist.
DO $$
DECLARE
	bad_rows text;
	bad_count integer;
BEGIN
	SELECT COUNT(*)
	INTO bad_count
	FROM _vehicle_model_generations_import AS i
	WHERE
		i.auto_model_id IS NOT NULL
		AND NOT EXISTS (
			SELECT 1
			FROM public.vehicle_models AS vm
			WHERE vm.id = i.auto_model_id
		);

	SELECT string_agg(
		format(
			'csv_line=%s, id=%s, auto_model_id=%s, generation_num=%s, prod_index=%s',
			i.import_row_num + 1,
			i.id,
			i.auto_model_id,
			i.generation_num,
			COALESCE(i.prod_index, '<NULL>')
		),
		E'\n'
	)
	INTO bad_rows
	FROM (
		SELECT *
		FROM _vehicle_model_generations_import AS i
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

-- Check year_from constraint with verbose error.
DO $$
DECLARE
	bad_rows text;
	bad_count integer;
BEGIN
	SELECT COUNT(*)
	INTO bad_count
	FROM _vehicle_model_generations_import AS i
	WHERE
		i.year_from IS NOT NULL
		AND (
			i.year_from < 1900
			OR i.year_from > 2100
		);

	SELECT string_agg(
		format(
			'csv_line=%s, id=%s, auto_model_id=%s, generation_num=%s, prod_index=%s, year_from=%s, year_to=%s',
			i.import_row_num + 1,
			i.id,
			i.auto_model_id,
			i.generation_num,
			COALESCE(i.prod_index, '<NULL>'),
			i.year_from,
			COALESCE(i.year_to::text, '<NULL>')
		),
		E'\n'
	)
	INTO bad_rows
	FROM (
		SELECT *
		FROM _vehicle_model_generations_import AS i
		WHERE
			i.year_from IS NOT NULL
			AND (
				i.year_from < 1900
				OR i.year_from > 2100
			)
		ORDER BY i.import_row_num
		LIMIT 20
	) AS i;

	IF bad_count > 0 THEN
		RAISE EXCEPTION USING MESSAGE =
			format(
				'Some year_from values are outside allowed range 1900..2100. Total bad rows: %s. First bad rows:',
				bad_count
			) ||
			E'\n' ||
			bad_rows;
	END IF;
END $$;

-- Check year_to constraint with verbose error.
DO $$
DECLARE
	bad_rows text;
	bad_count integer;
BEGIN
	SELECT COUNT(*)
	INTO bad_count
	FROM _vehicle_model_generations_import AS i
	WHERE
		i.year_to IS NOT NULL
		AND (
			i.year_to < 1900
			OR i.year_to > 2100
		);

	SELECT string_agg(
		format(
			'csv_line=%s, id=%s, auto_model_id=%s, generation_num=%s, prod_index=%s, year_from=%s, year_to=%s',
			i.import_row_num + 1,
			i.id,
			i.auto_model_id,
			i.generation_num,
			COALESCE(i.prod_index, '<NULL>'),
			COALESCE(i.year_from::text, '<NULL>'),
			i.year_to
		),
		E'\n'
	)
	INTO bad_rows
	FROM (
		SELECT *
		FROM _vehicle_model_generations_import AS i
		WHERE
			i.year_to IS NOT NULL
			AND (
				i.year_to < 1900
				OR i.year_to > 2100
			)
		ORDER BY i.import_row_num
		LIMIT 20
	) AS i;

	IF bad_count > 0 THEN
		RAISE EXCEPTION USING MESSAGE =
			format(
				'Some year_to values are outside allowed range 1900..2100. Total bad rows: %s. First bad rows:',
				bad_count
			) ||
			E'\n' ||
			bad_rows;
	END IF;
END $$;

-- Check year range constraint with verbose error.
DO $$
DECLARE
	bad_rows text;
	bad_count integer;
BEGIN
	SELECT COUNT(*)
	INTO bad_count
	FROM _vehicle_model_generations_import AS i
	WHERE
		i.year_from IS NOT NULL
		AND i.year_to IS NOT NULL
		AND i.year_to < i.year_from;

	SELECT string_agg(
		format(
			'csv_line=%s, id=%s, auto_model_id=%s, generation_num=%s, prod_index=%s, year_from=%s, year_to=%s',
			i.import_row_num + 1,
			i.id,
			i.auto_model_id,
			i.generation_num,
			COALESCE(i.prod_index, '<NULL>'),
			i.year_from,
			i.year_to
		),
		E'\n'
	)
	INTO bad_rows
	FROM (
		SELECT *
		FROM _vehicle_model_generations_import AS i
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

INSERT INTO public.vehicle_model_generations (
	id,
	vehicle_model_id,
	generation_num,
	year_from,
	year_to,
	restyling_code,
	region_code,
	display_name,
	avito_title_name,
	is_active,
	sort_order,
	created_at,
	updated_at
)
SELECT
	id,
	auto_model_id AS vehicle_model_id,
	generation_num,
	year_from,
	year_to,
	NULL AS restyling_code,
	NULL AS region_code,
	NULL AS display_name,
	NULL AS avito_title_name,
	true AS is_active,
	100 AS sort_order,
	now() AS created_at,
	now() AS updated_at
FROM _vehicle_model_generations_import
ON CONFLICT (id) DO UPDATE SET
	vehicle_model_id = EXCLUDED.vehicle_model_id,
	generation_num = EXCLUDED.generation_num,
	year_from = EXCLUDED.year_from,
	year_to = EXCLUDED.year_to,
	restyling_code = EXCLUDED.restyling_code,
	region_code = EXCLUDED.region_code,
	display_name = EXCLUDED.display_name,
	avito_title_name = EXCLUDED.avito_title_name,
	updated_at = now();

SELECT setval(
	pg_get_serial_sequence('public.vehicle_model_generations', 'id'),
	COALESCE((SELECT MAX(id) FROM public.vehicle_model_generations), 1),
	true
);

COMMIT;
