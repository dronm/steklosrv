BEGIN;

/*
 * The compact panel shows the fixed AGC Eurocode legend from the reference
 * workbook. This is presentation metadata only. The parser still preserves
 * the actual source codes in products.features[*].eurocode_option_codes.
 */
ALTER TABLE public.glass_feature_panel_items
	ADD COLUMN eurocode_option_code text;

ALTER TABLE public.glass_feature_panel_items
	ADD CONSTRAINT glass_feature_panel_items_eurocode_option_code_check
	CHECK (
		eurocode_option_code IS NULL
		OR btrim(eurocode_option_code) <> ''
	);

UPDATE public.glass_feature_panel_items
SET eurocode_option_code = CASE feature_code
	WHEN 'silkscreen_windows' THEN 'P'
	WHEN 'rain_sensor' THEN 'M'
	WHEN 'humidity_sensor' THEN 'O'
	WHEN 'vin_window' THEN 'V'
	WHEN 'universal_mount' THEN 'I'
	WHEN 'additional_equipment' THEN 'W'
	WHEN 'encapsulation' THEN 'Z'
	WHEN 'adas_camera' THEN 'C'
	WHEN 'wiper_heat' THEN 'H'
	WHEN 'full_heat_wire' THEN 'H'
	WHEN 'full_heat_film' THEN 'K'
	WHEN 'antenna' THEN 'A'
	WHEN 'era_glonass_antenna' THEN 'E'
	WHEN 'gps_antenna' THEN 'G'
	WHEN 'tv_antenna' THEN 'J'
	ELSE NULL
END;

UPDATE public.glass_feature_panel_items
SET label = 'обогрев щеток'
WHERE feature_code = 'wiper_heat';

UPDATE public.glass_feature_panel_items
SET
	panel_code = 'windows',
	label = 'VIN-окно',
	sort_order = 70,
	eurocode_option_code = 'V'
WHERE feature_code = 'vin_window';

INSERT INTO public.glass_feature_panel_items (
	panel_code,
	item_type,
	feature_code,
	parameter_code,
	static_value,
	label,
	sort_order,
	eurocode_option_code
)
SELECT
	'windows',
	'feature',
	'vin_window',
	NULL,
	NULL,
	'VIN-окно',
	70,
	'V'
WHERE NOT EXISTS (
	SELECT 1
	FROM public.glass_feature_panel_items
	WHERE feature_code = 'vin_window'
);

DROP VIEW public.glass_feature_panel_items_list;

CREATE VIEW public.glass_feature_panel_items_list AS
SELECT
	item.id,
	panel.code AS panel_code,
	panel.name AS panel_name,
	panel.sort_order AS panel_sort_order,
	item.item_type,
	item.feature_code,
	item.parameter_code,
	item.static_value,
	item.eurocode_option_code,
	item.label,
	item.sort_order
FROM public.glass_feature_panel_items AS item
JOIN public.glass_feature_panels AS panel
	ON panel.code = item.panel_code
WHERE panel.is_active
	AND item.is_active;

COMMIT;
