BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'glassFeatureParameter.create',
	'glassFeatureParameter.list',
	'glassFeatureParameter.detail',
	'glassFeatureParameter.update',
	'glassFeatureParameter.delete',
	'glassFeatureParameterFeature.create',
	'glassFeatureParameterFeature.list',
	'glassFeatureParameterFeature.detail',
	'glassFeatureParameterFeature.update',
	'glassFeatureParameterFeature.delete',
	'glassFeatureParameterValue.create',
	'glassFeatureParameterValue.list',
	'glassFeatureParameterValue.detail',
	'glassFeatureParameterValue.update',
	'glassFeatureParameterValue.delete',
	'productFeatureParameter.list',
	'productFeatureParameter.update',
	'productFeatureParameter.reset',
	'productFeatureParameterValue.list',
	'productFeatureParameterValue.detail',
	'productFeatureParameterOverride.list',
	'productFeatureParameterOverride.detail'
);

DELETE FROM public.permissions
WHERE code IN (
	'glassFeatureParameter.create',
	'glassFeatureParameter.list',
	'glassFeatureParameter.detail',
	'glassFeatureParameter.update',
	'glassFeatureParameter.delete',
	'glassFeatureParameterFeature.create',
	'glassFeatureParameterFeature.list',
	'glassFeatureParameterFeature.detail',
	'glassFeatureParameterFeature.update',
	'glassFeatureParameterFeature.delete',
	'glassFeatureParameterValue.create',
	'glassFeatureParameterValue.list',
	'glassFeatureParameterValue.detail',
	'glassFeatureParameterValue.update',
	'glassFeatureParameterValue.delete',
	'productFeatureParameter.list',
	'productFeatureParameter.update',
	'productFeatureParameter.reset',
	'productFeatureParameterValue.list',
	'productFeatureParameterValue.detail',
	'productFeatureParameterOverride.list',
	'productFeatureParameterOverride.detail'
);

DROP VIEW IF EXISTS public.product_feature_parameter_values_list;
DROP VIEW IF EXISTS public.glass_feature_parameter_values_list;
DROP VIEW IF EXISTS public.glass_feature_parameter_features_list;

DROP TRIGGER IF EXISTS glass_feature_parameter_value_guard
	ON public.glass_feature_parameter_values;
DROP FUNCTION IF EXISTS public.glass_feature_parameter_value_guard();

DROP TRIGGER IF EXISTS product_feature_parameter_override_validate
	ON public.product_feature_parameter_overrides;
DROP FUNCTION IF EXISTS public.product_feature_parameter_override_validate();

DROP TRIGGER IF EXISTS product_feature_parameter_value_validate
	ON public.product_feature_parameter_values;
DROP FUNCTION IF EXISTS public.product_feature_parameter_value_validate();

DROP TABLE IF EXISTS public.product_feature_parameter_overrides;
DROP TABLE IF EXISTS public.product_feature_parameter_values;
DROP TABLE IF EXISTS public.glass_feature_parameter_values;
DROP TABLE IF EXISTS public.glass_feature_parameter_features;
DROP TABLE IF EXISTS public.glass_feature_parameters;

COMMIT;
