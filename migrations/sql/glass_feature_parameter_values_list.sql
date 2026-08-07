BEGIN;

CREATE OR REPLACE VIEW public.glass_feature_parameter_values_list AS
SELECT
	value.id,
	value.parameter_code,
	json_build_object(
		'keys', json_build_object('code', parameter.code),
		'descr', parameter.name
	) AS parameter,
	value.code,
	value.name_short,
	value.name,
	value.description,
	value.sort_order,
	value.is_active
FROM public.glass_feature_parameter_values AS value
JOIN public.glass_feature_parameters AS parameter
	ON parameter.code = value.parameter_code;

COMMIT;
