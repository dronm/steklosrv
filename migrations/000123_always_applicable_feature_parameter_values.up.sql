BEGIN;

-- Keep the effective-value database guard consistent with the service layer and
-- product_feature_parameter_override_validate(). Parameters marked as always
-- applicable, such as connector_type, do not require a selected glass feature.
CREATE OR REPLACE FUNCTION public.product_feature_parameter_value_validate()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
	parameter_row public.glass_feature_parameters%ROWTYPE;
	catalogue_parameter_code text;
	catalogue_value_active boolean;
	current_count integer;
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

	IF parameter_row.value_type = 'catalogue' THEN
		IF NEW.catalogue_value_id IS NULL
			OR NEW.integer_value IS NOT NULL
			OR NEW.boolean_value IS NOT NULL
			OR NEW.text_value IS NOT NULL THEN
			RAISE EXCEPTION 'parameter % requires a catalogue value', NEW.parameter_code
				USING ERRCODE = '23514';
		END IF;

		SELECT parameter_code, is_active
		INTO catalogue_parameter_code, catalogue_value_active
		FROM public.glass_feature_parameter_values
		WHERE id = NEW.catalogue_value_id;

		IF catalogue_parameter_code IS DISTINCT FROM NEW.parameter_code THEN
			RAISE EXCEPTION 'catalogue value % does not belong to parameter %',
				NEW.catalogue_value_id,
				NEW.parameter_code
				USING ERRCODE = '23514';
		END IF;
		IF NEW.source = 'parsed' AND NOT catalogue_value_active THEN
			RAISE EXCEPTION 'parsed parameter % requires an active catalogue value', NEW.parameter_code
				USING ERRCODE = '23514';
		END IF;
	ELSIF parameter_row.value_type = 'integer' THEN
		IF NEW.integer_value IS NULL
			OR NEW.catalogue_value_id IS NOT NULL
			OR NEW.boolean_value IS NOT NULL
			OR NEW.text_value IS NOT NULL THEN
			RAISE EXCEPTION 'parameter % requires an integer value', NEW.parameter_code
				USING ERRCODE = '23514';
		END IF;
		IF parameter_row.integer_min IS NOT NULL
			AND NEW.integer_value < parameter_row.integer_min THEN
			RAISE EXCEPTION 'parameter % must be at least %', NEW.parameter_code, parameter_row.integer_min
				USING ERRCODE = '23514';
		END IF;
		IF parameter_row.integer_max IS NOT NULL
			AND NEW.integer_value > parameter_row.integer_max THEN
			RAISE EXCEPTION 'parameter % must not exceed %', NEW.parameter_code, parameter_row.integer_max
				USING ERRCODE = '23514';
		END IF;
	ELSIF parameter_row.value_type = 'boolean' THEN
		IF NEW.boolean_value IS NULL
			OR NEW.catalogue_value_id IS NOT NULL
			OR NEW.integer_value IS NOT NULL
			OR NEW.text_value IS NOT NULL THEN
			RAISE EXCEPTION 'parameter % requires a boolean value', NEW.parameter_code
				USING ERRCODE = '23514';
		END IF;
	ELSIF parameter_row.value_type = 'text' THEN
		IF NEW.text_value IS NULL
			OR NEW.catalogue_value_id IS NOT NULL
			OR NEW.integer_value IS NOT NULL
			OR NEW.boolean_value IS NOT NULL THEN
			RAISE EXCEPTION 'parameter % requires a text value', NEW.parameter_code
				USING ERRCODE = '23514';
		END IF;
	END IF;

	IF NOT parameter_row.allows_multiple THEN
		SELECT count(*)
		INTO current_count
		FROM public.product_feature_parameter_values
		WHERE product_id = NEW.product_id
			AND parameter_code = NEW.parameter_code
			AND id IS DISTINCT FROM NEW.id;

		IF current_count > 0 THEN
			RAISE EXCEPTION 'parameter % does not allow multiple values', NEW.parameter_code
				USING ERRCODE = '23505';
		END IF;
	END IF;

	RETURN NEW;
END;
$$;

COMMIT;
