BEGIN;

ALTER TABLE public.glass_feature_parameters
	ADD COLUMN is_always_applicable boolean NOT NULL DEFAULT false;

COMMENT ON COLUMN public.glass_feature_parameters.is_always_applicable IS
	'When true, the parameter can be edited independently of selected glass features.';

-- Always-applicable parameters must pass the same database guard as ordinary
-- feature-owned parameters.
CREATE OR REPLACE FUNCTION public.product_feature_parameter_override_validate()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
	parameter_row public.glass_feature_parameters%ROWTYPE;
	value_code text;
	value_count integer;
	distinct_count integer;
BEGIN
	SELECT *
	INTO parameter_row
	FROM public.glass_feature_parameters
	WHERE code = NEW.parameter_code;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'feature parameter % does not exist', NEW.parameter_code
			USING ERRCODE = '23503';
	END IF;

	IF NOT parameter_row.is_active THEN
		RAISE EXCEPTION 'feature parameter % is inactive', NEW.parameter_code
			USING ERRCODE = '23514';
	END IF;

	IF NOT parameter_row.is_always_applicable AND NOT EXISTS (
		SELECT 1
		FROM public.products AS product
		CROSS JOIN LATERAL jsonb_array_elements(
			CASE
				WHEN jsonb_typeof(product.features) = 'array' THEN product.features
				ELSE '[]'::jsonb
			END
		) AS feature(value)
		JOIN public.glass_feature_parameter_features AS mapping
			ON mapping.glass_feature_code = feature.value->>'glass_feature_code'
		WHERE product.id = NEW.product_id
			AND mapping.parameter_code = NEW.parameter_code
	) THEN
		RAISE EXCEPTION 'feature parameter % is not applicable to product %', NEW.parameter_code, NEW.product_id
			USING ERRCODE = '23514';
	END IF;

	IF NEW.is_removed THEN
		IF NEW.value IS NOT NULL THEN
			RAISE EXCEPTION 'removed parameter override must not contain a value'
				USING ERRCODE = '23514';
		END IF;
		RETURN NEW;
	END IF;

	IF NEW.value IS NULL THEN
		RAISE EXCEPTION 'parameter override value is required'
			USING ERRCODE = '23514';
	END IF;

	IF parameter_row.value_type = 'catalogue' THEN
		IF parameter_row.allows_multiple THEN
			IF jsonb_typeof(NEW.value) <> 'array' OR jsonb_array_length(NEW.value) = 0 THEN
				RAISE EXCEPTION 'parameter % requires a non-empty array of catalogue codes', NEW.parameter_code
					USING ERRCODE = '23514';
			END IF;

			SELECT count(*), count(DISTINCT item.value)
			INTO value_count, distinct_count
			FROM jsonb_array_elements_text(NEW.value) AS item(value);

			IF value_count <> distinct_count THEN
				RAISE EXCEPTION 'parameter % contains repeated catalogue codes', NEW.parameter_code
					USING ERRCODE = '23514';
			END IF;

			FOR value_code IN
				SELECT item.value
				FROM jsonb_array_elements_text(NEW.value) AS item(value)
			LOOP
				IF NOT EXISTS (
					SELECT 1
					FROM public.glass_feature_parameter_values
					WHERE parameter_code = NEW.parameter_code
						AND code = value_code
						AND is_active
				) THEN
					RAISE EXCEPTION 'unknown active catalogue value %.%', NEW.parameter_code, value_code
						USING ERRCODE = '23514';
				END IF;
			END LOOP;
		ELSE
			IF jsonb_typeof(NEW.value) <> 'string' THEN
				RAISE EXCEPTION 'parameter % requires one catalogue code', NEW.parameter_code
					USING ERRCODE = '23514';
			END IF;
			value_code := NEW.value #>> '{}';
			IF NOT EXISTS (
				SELECT 1
				FROM public.glass_feature_parameter_values
				WHERE parameter_code = NEW.parameter_code
					AND code = value_code
					AND is_active
			) THEN
				RAISE EXCEPTION 'unknown active catalogue value %.%', NEW.parameter_code, value_code
					USING ERRCODE = '23514';
			END IF;
		END IF;
	ELSIF parameter_row.value_type = 'integer' THEN
		IF jsonb_typeof(NEW.value) <> 'number'
			OR (NEW.value #>> '{}') !~ '^-?[0-9]+$' THEN
			RAISE EXCEPTION 'parameter % requires an integer JSON value', NEW.parameter_code
				USING ERRCODE = '23514';
		END IF;
		IF parameter_row.integer_min IS NOT NULL
			AND (NEW.value #>> '{}')::integer < parameter_row.integer_min THEN
			RAISE EXCEPTION 'parameter % must be at least %', NEW.parameter_code, parameter_row.integer_min
				USING ERRCODE = '23514';
		END IF;
		IF parameter_row.integer_max IS NOT NULL
			AND (NEW.value #>> '{}')::integer > parameter_row.integer_max THEN
			RAISE EXCEPTION 'parameter % must not exceed %', NEW.parameter_code, parameter_row.integer_max
				USING ERRCODE = '23514';
		END IF;
	ELSIF parameter_row.value_type = 'boolean' THEN
		IF jsonb_typeof(NEW.value) <> 'boolean' THEN
			RAISE EXCEPTION 'parameter % requires a boolean JSON value', NEW.parameter_code
				USING ERRCODE = '23514';
		END IF;
	ELSIF parameter_row.value_type = 'text' THEN
		IF jsonb_typeof(NEW.value) <> 'string' THEN
			RAISE EXCEPTION 'parameter % requires a text JSON value', NEW.parameter_code
				USING ERRCODE = '23514';
		END IF;
	END IF;

	RETURN NEW;
END;
$$;

-- Window mounting belongs to the humidity-sensor option. It is required only
-- while O / humidity_sensor is selected.
DELETE FROM public.glass_feature_parameter_features
WHERE parameter_code = 'silkscreen_window_mount';

INSERT INTO public.glass_feature_parameter_features (
	parameter_code,
	glass_feature_code,
	is_required
)
VALUES ('silkscreen_window_mount', 'humidity_sensor', true);

-- Connectors are an independent product parameter. NULL means unknown (???),
-- while the explicit catalogue value "none" is displayed as '-'.
INSERT INTO public.glass_feature_parameters (
	code,
	name_short,
	name,
	description,
	value_type,
	allows_multiple,
	integer_min,
	integer_max,
	sort_order,
	is_active,
	is_always_applicable
)
VALUES (
	'connector_type',
	'разъёмы',
	'тип разъёмов',
	'Наличие оригинальных электрических разъёмов на стекле.',
	'catalogue',
	false,
	NULL,
	NULL,
	450,
	true,
	true
);

INSERT INTO public.glass_feature_parameter_values (
	parameter_code,
	code,
	name_short,
	name,
	description,
	sort_order,
	is_active
)
VALUES
	('connector_type', 'original', 'оригинал', 'оригинальные разъёмы', 'На стекле предусмотрены оригинальные разъёмы.', 10, true),
	('connector_type', 'none', '-', 'разъёмы отсутствуют', 'Разъёмы на стекле отсутствуют.', 20, true);

UPDATE public.glass_feature_panel_items
SET
	item_type = 'parameter',
	parameter_code = 'connector_type',
	static_value = NULL
WHERE panel_code = 'fittings'
	AND label = 'разъёмы';

-- Camera form is a single choice and must be rendered by the standard carousel.
UPDATE public.glass_feature_parameters
SET allows_multiple = false
WHERE code = 'camera_shape';

WITH ranked AS (
	SELECT
		id,
		row_number() OVER (
			PARTITION BY product_id, parameter_code
			ORDER BY line_num, id
		) AS row_num
	FROM public.product_feature_parameter_values
	WHERE parameter_code = 'camera_shape'
)
DELETE FROM public.product_feature_parameter_values AS value
USING ranked
WHERE value.id = ranked.id
	AND ranked.row_num > 1;

ALTER TABLE public.product_feature_parameter_overrides
	DISABLE TRIGGER product_feature_parameter_override_validate;

UPDATE public.product_feature_parameter_overrides
SET value = to_jsonb(value->>0)
WHERE parameter_code = 'camera_shape'
	AND NOT is_removed
	AND jsonb_typeof(value) = 'array'
	AND jsonb_array_length(value) > 0;

UPDATE public.product_feature_parameter_overrides
SET
	value = NULL,
	is_removed = true
WHERE parameter_code = 'camera_shape'
	AND NOT is_removed
	AND jsonb_typeof(value) = 'array'
	AND jsonb_array_length(value) = 0;

ALTER TABLE public.product_feature_parameter_overrides
	ENABLE TRIGGER product_feature_parameter_override_validate;

COMMIT;
