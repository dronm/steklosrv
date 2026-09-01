BEGIN;

DELETE FROM public.card_block_lines AS line
USING public.card_blocks AS block
WHERE block.id = line.card_block_id
	AND (
		(block.code = 'technical_characteristics' AND line.code NOT IN (
			'technical_heading',
			'glass_type',
			'installation_side',
			'technical_data'
		))
		OR block.code IN ('catalogue_numbers', 'applicability')
	);

WITH line_data(code, name, text_template, renderer_code, params) AS (
	VALUES
		(
			'technical_heading',
			'Заголовок технических характеристик',
			'Технические характеристики:',
			NULL,
			'{"source_rows":[54,55,56,57]}'::jsonb
		),
		(
			'glass_type',
			'Тип автостекла',
			'Тип автостекла: {{ value }};',
			'glass_type',
			'{"source_rows":[58,59,60,61]}'::jsonb
		),
		(
			'installation_side',
			'Сторона установки',
			'Сторона установки: {{ value }}.',
			'installation_side',
			'{"source_rows":[62,63,64,65],"type_map":{"A":"спереди","B":"сзади","L":"слева","R":"справа"}}'::jsonb
		),
		(
			'technical_data',
			'Технические данные, фурнитура и сертификация',
			E'Технические данные:\n{{ value }}',
			'technical_data',
			$json${
				"source_rows": [66, 67, 68, 69, 71, 72, 74],
				"sections": [
					"glass_construction",
					"installation_side",
					"mounting_type",
					"condition",
					"dimensions",
					"weight",
					"brand",
					"manufacturer",
					"fittings",
					"certification"
				],
				"construction_text": {
					"laminated": "Стекло безопасное ветровое многослойное безосколочное гнутое для транспортных средств товарного знака - ",
					"tempered": "Стекло безопасное заднее гнутое для транспортных средств товарного знака - "
				}
			}$json$::jsonb
		)
)
UPDATE public.card_block_lines AS line
SET
	name = source.name,
	text_template = source.text_template,
	renderer_code = source.renderer_code,
	condition = '{}'::jsonb,
	params = source.params,
	selection_group = NULL,
	priority = 100,
	is_active = true
FROM public.card_blocks AS block
JOIN line_data AS source ON true
WHERE block.id = line.card_block_id
	AND block.code = 'technical_characteristics'
	AND line.code = source.code;

UPDATE public.card_block_lines AS line
SET condition = replace(line.condition::text, '"solar_control"', '"athermal"')::jsonb
FROM public.card_blocks AS block
WHERE block.id = line.card_block_id
	AND block.code = 'base_description'
	AND line.code IN (
		'athermal_agc_explanation',
		'athermal_mgc_explanation',
		'athermal_ng_explanation',
		'athermal_bor_explanation',
		'acoustic_athermal_agc_benefit',
		'acoustic_athermal_mgc_benefit',
		'athermal_agc_benefit',
		'athermal_mgc_benefit'
	);

WITH source_data(code, source_rows) AS (
	VALUES
		('product_intro', '[8,9,10,11]'::jsonb),
		('glass_properties', '[12,13,14,15]'::jsonb),
		('vehicle_applicability', '[16,17,18,19]'::jsonb),
		('characteristics_match_photos', '[21,22,23,24]'::jsonb),
		('acoustic_price_warning', '[25,26,27,28]'::jsonb),
		('acoustic_marking', '[29,30,31,32]'::jsonb),
		('acoustic_film', '[33,34,35,36]'::jsonb),
		('acoustic_noise_warning', '[37,38,39,40]'::jsonb),
		('athermal_agc_explanation', '[45,46,47,48]'::jsonb),
		('athermal_mgc_explanation', '[45,46,47,48]'::jsonb),
		('athermal_ng_explanation', '[45,46,47,48]'::jsonb),
		('athermal_bor_explanation', '[45,46,47,48]'::jsonb),
		('acoustic_athermal_agc_benefit', '[49,50,51,52]'::jsonb),
		('acoustic_athermal_mgc_benefit', '[49,50,51,52]'::jsonb),
		('acoustic_agc_benefit', '[49,50,51,52]'::jsonb),
		('acoustic_mgc_benefit', '[49,50,51,52]'::jsonb),
		('athermal_agc_benefit', '[49,50,51,52]'::jsonb),
		('athermal_mgc_benefit', '[49,50,51,52]'::jsonb)
)
UPDATE public.card_block_lines AS line
SET params = (line.params - 'source_range' - 'workbook_line')
	|| jsonb_build_object('source_rows', source.source_rows)
FROM public.card_blocks AS block
JOIN source_data AS source ON true
WHERE block.id = line.card_block_id
	AND block.code = 'base_description'
	AND line.code = source.code;

UPDATE public.card_blocks
SET
	description = CASE code
		WHEN 'base_description' THEN 'Общее описание товара, применяемость и условные рекламные строки из строк 7–52 файла texts.xlsx.'
		WHEN 'technical_characteristics' THEN 'Структура технического описания из строк 53–74 файла texts.xlsx.'
		WHEN 'catalogue_numbers' THEN 'Раздел присутствует в исходном файле, но правила пока не заполнены.'
		WHEN 'applicability' THEN 'Раздел присутствует в исходном файле, но правила пока не заполнены.'
		ELSE description
	END,
	is_active = CASE
		WHEN code IN ('catalogue_numbers', 'applicability') THEN false
		ELSE is_active
	END
WHERE code IN (
	'base_description',
	'technical_characteristics',
	'catalogue_numbers',
	'applicability'
);

COMMIT;
