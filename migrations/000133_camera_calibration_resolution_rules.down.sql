BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'cameraCalibrationResolutionRule.create',
	'cameraCalibrationResolutionRule.list',
	'cameraCalibrationResolutionRule.detail',
	'cameraCalibrationResolutionRule.update',
	'cameraCalibrationResolutionRule.delete'
);

DELETE FROM public.permissions
WHERE code IN (
	'cameraCalibrationResolutionRule.create',
	'cameraCalibrationResolutionRule.list',
	'cameraCalibrationResolutionRule.detail',
	'cameraCalibrationResolutionRule.update',
	'cameraCalibrationResolutionRule.delete'
);

DROP VIEW IF EXISTS public.camera_calibration_resolution_rules_list;
DROP TRIGGER IF EXISTS camera_calibration_resolution_rules_guard
	ON public.camera_calibration_resolution_rules;
DROP FUNCTION IF EXISTS public.camera_calibration_resolution_rule_guard();
DROP TABLE IF EXISTS public.camera_calibration_resolution_rules;

UPDATE public.glass_feature_parameter_values
SET description = CASE code
	WHEN 'static' THEN 'Камера калибруется на неподвижном автомобиле с использованием стенда или мишеней.'
	WHEN 'dynamic' THEN 'Камера калибруется в движении по заданной процедуре производителя автомобиля.'
	WHEN 'static_dynamic' THEN 'Для камеры требуется последовательное выполнение статической и динамической калибровки.'
	WHEN 'kafas' THEN 'Калибровка камеры системы KAFAS по процедуре производителя.'
	WHEN 'afl' THEN 'Калибровка камеры или оптической системы AFL по процедуре производителя.'
	ELSE description
END
WHERE parameter_code = 'camera_calibration'
	AND code IN ('static', 'dynamic', 'static_dynamic', 'kafas', 'afl');

DELETE FROM public.glass_feature_parameter_values AS value
WHERE value.parameter_code = 'camera_calibration'
	AND value.code IN (
		'afl_plus',
		'ils',
		'digital',
		'matrix',
		'pdls',
		'afs',
		'iq',
		'tss',
		'lss',
		'eyesight',
		'not_required',
		'required',
		'unknown'
	)
	AND NOT EXISTS (
		SELECT 1
		FROM public.product_feature_parameter_values AS product_value
		WHERE product_value.catalogue_value_id = value.id
	);

COMMIT;
