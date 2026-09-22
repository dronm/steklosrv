BEGIN;

UPDATE public.card_block_lines AS line
SET params = line.params - 'separator_before'
FROM public.card_blocks AS block
WHERE block.id = line.card_block_id
	AND (
		(block.code = 'base_description' AND line.code = 'characteristics_match_photos')
		OR (
			block.code = 'technical_characteristics'
			AND line.code IN ('fittings_heading', 'certification_heading')
		)
	);

UPDATE public.card_block_lines AS line
SET params = line.params - 'separator_before' - 'separator_before_condition'
FROM public.card_blocks AS block
WHERE block.id = line.card_block_id
	AND block.code = 'base_description'
	AND line.code IN (
		'athermal_agc_explanation',
		'athermal_mgc_explanation',
		'athermal_ng_explanation',
		'athermal_bor_explanation'
	);

DELETE FROM public.card_block_lines AS line
USING public.card_blocks AS block
WHERE block.id = line.card_block_id
	AND (
		(
			block.code = 'applicability'
			AND line.code IN (
				'applicability_intro',
				'applicability_vehicles',
				'applicability_note_heading',
				'applicability_steering',
				'applicability_annotations',
				'applicability_calibration'
			)
		)
		OR (
			block.code = 'options'
			AND line.code IN (
				'options_heading',
				'option_light_sensor',
				'option_rain_sensor',
				'option_humidity_sensor',
				'option_era_glonass',
				'option_adas_camera',
				'option_camera_heat',
				'option_wiper_heat',
				'option_full_heat_wire',
				'option_full_heat_film',
				'option_antenna',
				'option_solar_control',
				'option_athermal',
				'option_acoustic',
				'option_hud',
				'option_sun_strip',
				'option_left_hand_drive',
				'option_right_hand_drive',
				'option_vin_window'
			)
		)
	);

UPDATE public.card_blocks
SET
	description = CASE code
		WHEN 'applicability' THEN 'Заголовок раздела применяемости из строк 178–182 файла texts.xlsx.'
		WHEN 'options' THEN 'Раздел присутствует в исходном файле, но правила пока не заполнены.'
		ELSE description
	END,
	is_active = CASE
		WHEN code = 'options' THEN false
		ELSE is_active
	END
WHERE code IN ('applicability', 'options');

UPDATE public.glass_feature_parameter_features
SET is_required = true
WHERE parameter_code = 'camera_count'
	AND glass_feature_code = 'adas_camera';

-- The value guard intentionally retains a value that has already been used
-- by a product, matching the rollback policy of migration 000133.
DELETE FROM public.glass_feature_parameter_values AS value
WHERE (value.parameter_code, value.code) IN (
		('sensor_shape', 'unknown'),
		('option_mount_type', 'none'),
		('option_mount_type', 'unknown'),
		('moulding_type', 'unknown'),
		('camera_shape', 'unknown')
	)
	AND NOT EXISTS (
		SELECT 1
		FROM public.product_feature_parameter_values AS product_value
		WHERE product_value.catalogue_value_id = value.id
	)
	AND NOT EXISTS (
		SELECT 1
		FROM public.product_feature_parameter_overrides AS override
		JOIN public.glass_feature_parameters AS parameter
			ON parameter.code = override.parameter_code
		WHERE override.parameter_code = value.parameter_code
			AND NOT override.is_removed
			AND (
				(parameter.allows_multiple AND override.value ? value.code)
				OR (
					NOT parameter.allows_multiple
					AND override.value = to_jsonb(value.code)
				)
			)
	);

-- Restore the producer rows that existed before this workbook refresh.
-- Rows first introduced by 000143 carry the migration marker and can be
-- removed without touching producers added independently by an operator.
WITH producer_data(item_code, name, marketplace_label, description, sort_order) AS (
	VALUES
		('AGC', 'AGC Automotive', 'AGC Automotive (Япония)', 'БСЗ / AGC Automotive (японское качество) - № 1 в мире по производству автостекла!', 10),
		('БОР', 'БОР', 'БОР (Россия)', 'БСЗ / AGC Automotive (японское качество) - № 1 в мире по производству автостекла!', 11),
		('NG', 'NordGlass', 'NordGlass (Европа)', 'AGC Automotive (японское качество) - № 1 в мире по производству автостекла!', 12),
		('Sekurit', 'Sekurit', 'Sekurit (Франция)', 'Sekurit Saint-Gobain (европейское качество)', 13),
		('Splintex', 'Splintex', 'Splintex (Япония)', 'AGC Automotive (японское качество) - № 1 в мире по производству автостекла!', 14),
		('Skoda', 'Skoda', 'Skoda (Чехия)', 'VAG (европейское качество)', 15),
		('FYG', 'Fuyao', 'Fuyao (Китай)', 'Fuyao Glass', 16),
		('ГАЗ', 'ГАЗ', 'ГАЗ (Россия)', 'БСЗ / AGC Automotive (японское качество) - № 1 в мире по производству автостекла!', 17),
		('Benson', 'Benson', 'Benson (Китай)', 'Dongguan Benson Automobile Glass Co.', 18),
		('XYG', 'XYG', 'XYG (Китай)', 'Xinyi Glass', 19)
)
UPDATE public.catalogue_items AS item
SET
	name = producer_data.name,
	marketplace_label = producer_data.marketplace_label,
	description = producer_data.description,
	sort_order = producer_data.sort_order,
	is_active = true,
	updated_at = now()
FROM producer_data
WHERE item.group_code = 'producer'
	AND item.item_code = producer_data.item_code
	AND item.attrs->>'seed_migration' IS DISTINCT FROM '000143';

DELETE FROM public.catalogue_items
WHERE group_code = 'producer'
	AND attrs->>'seed_migration' = '000143';

UPDATE public.catalogue_groups
SET
	source_sheet = 'БД',
	source_range = 'A34:G45',
	updated_at = now()
WHERE code = 'producer';

COMMIT;
