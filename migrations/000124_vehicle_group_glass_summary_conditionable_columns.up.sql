BEGIN;

-- Conditions are meaningful only for the feature/value columns shown between
-- "акустик" and "антенны" in the subgroup summary. Identity columns remain
-- read-only and cannot own footer conditions.
UPDATE public.vehicle_group_glass_summary_columns
SET is_conditionable = code IN (
	'acoustic',
	'protection',
	'projection',
	'sun_strip',
	'steering',
	'rain_light_sensor',
	'humidity_sensor',
	'camera_count',
	'camera_heat',
	'wiper_heat',
	'full_heat',
	'antennas'
);

DELETE FROM public.vehicle_group_variant_glass_summary_conditions AS condition
USING public.vehicle_group_glass_summary_columns AS summary_column
WHERE summary_column.code = condition.column_code
	AND NOT summary_column.is_conditionable;

COMMIT;
