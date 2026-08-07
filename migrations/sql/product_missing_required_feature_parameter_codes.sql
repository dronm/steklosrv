CREATE OR REPLACE FUNCTION public.product_missing_required_feature_parameter_codes(
	p_product_id integer
)
RETURNS text[]
LANGUAGE sql
STABLE
AS $$
	WITH selected_features AS (
		SELECT DISTINCT feature.value->>'glass_feature_code' AS code
		FROM public.products AS product
		CROSS JOIN LATERAL jsonb_array_elements(
			CASE
				WHEN jsonb_typeof(product.features) = 'array' THEN product.features
				ELSE '[]'::jsonb
			END
		) AS feature(value)
		WHERE product.id = p_product_id
			AND NULLIF(btrim(feature.value->>'glass_feature_code'), '') IS NOT NULL
	),
	required_parameters AS (
		SELECT DISTINCT
			parameter.code,
			parameter.value_type,
			parameter.sort_order
		FROM public.glass_feature_parameter_features AS mapping
		JOIN selected_features AS feature
			ON feature.code = mapping.glass_feature_code
		JOIN public.glass_feature_parameters AS parameter
			ON parameter.code = mapping.parameter_code
			AND parameter.is_active
		WHERE mapping.is_required
	)
	SELECT COALESCE(
		array_agg(required_parameter.code ORDER BY required_parameter.sort_order, required_parameter.code)
			FILTER (
				WHERE NOT EXISTS (
					SELECT 1
					FROM public.product_feature_parameter_values AS parameter_value
					WHERE parameter_value.product_id = p_product_id
						AND parameter_value.parameter_code = required_parameter.code
						AND CASE required_parameter.value_type
							WHEN 'catalogue' THEN parameter_value.catalogue_value_id IS NOT NULL
							WHEN 'integer' THEN parameter_value.integer_value IS NOT NULL
							WHEN 'boolean' THEN parameter_value.boolean_value IS NOT NULL
							WHEN 'text' THEN NULLIF(btrim(parameter_value.text_value), '') IS NOT NULL
							ELSE false
						END
				)
			),
		ARRAY[]::text[]
	)
	FROM required_parameters AS required_parameter;
$$;
