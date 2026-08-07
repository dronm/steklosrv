BEGIN;

UPDATE public.glass_feature_parameter_features
SET is_required = true
WHERE parameter_code = 'option_mount_type'
	AND glass_feature_code = 'humidity_sensor';

COMMIT;
