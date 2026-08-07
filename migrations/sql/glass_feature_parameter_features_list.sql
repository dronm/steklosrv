BEGIN;

CREATE OR REPLACE VIEW public.glass_feature_parameter_features_list AS
SELECT
	mapping.id,
	mapping.parameter_code,
	json_build_object(
		'keys', json_build_object('code', parameter.code),
		'descr', parameter.name
	) AS parameter,
	mapping.glass_feature_code,
	json_build_object(
		'keys', json_build_object('code', feature.code),
		'descr', feature.name
	) AS glass_feature,
	mapping.is_required
FROM public.glass_feature_parameter_features AS mapping
JOIN public.glass_feature_parameters AS parameter
	ON parameter.code = mapping.parameter_code
JOIN public.glass_features AS feature
	ON feature.code = mapping.glass_feature_code;

COMMIT;
