BEGIN;

-- O / humidity_sensor requires the Windows-panel mounting value
-- (silkscreen_window_mount). The separate Fittings-panel mounting parameter
-- remains applicable, but it is optional and must not keep the product-level
-- missing-required-parameter flag enabled after the Windows value is filled.
UPDATE public.glass_feature_parameter_features
SET is_required = false
WHERE parameter_code = 'option_mount_type'
	AND glass_feature_code = 'humidity_sensor';

COMMIT;
