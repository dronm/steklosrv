BEGIN;

CREATE OR REPLACE VIEW public.product_feature_parameter_values_list AS
SELECT
	value.id,
	value.product_id,
	value.parameter_code,
	json_build_object(
		'keys', json_build_object('code', parameter.code),
		'descr', parameter.name
	) AS parameter,
	value.catalogue_value_id,
	CASE
		WHEN catalogue_value.id IS NULL THEN NULL
		ELSE json_build_object(
			'keys', json_build_object('id', catalogue_value.id),
			'descr', catalogue_value.name
		)
	END AS catalogue_value,
	value.integer_value,
	value.boolean_value,
	value.text_value,
	value.source,
	value.line_num,
	value.created_at,
	value.updated_at
FROM public.product_feature_parameter_values AS value
JOIN public.glass_feature_parameters AS parameter
	ON parameter.code = value.parameter_code
LEFT JOIN public.glass_feature_parameter_values AS catalogue_value
	ON catalogue_value.id = value.catalogue_value_id;

COMMIT;
