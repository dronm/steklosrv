BEGIN;

-- texts.xlsx (2026-08-31) fills the complete technical-characteristics and
-- catalogue-number sections. Titles remain intentionally empty in the source.
UPDATE public.card_blocks
SET
	description = CASE code
		WHEN 'base_description' THEN 'Общее описание товара и условные рекламные строки из строк 16–61 файла texts.xlsx.'
		WHEN 'technical_characteristics' THEN 'Полные технические характеристики из строк 62–156 файла texts.xlsx.'
		WHEN 'catalogue_numbers' THEN 'Каталожные и оригинальные номера из строк 157–177 файла texts.xlsx.'
		WHEN 'applicability' THEN 'Заголовок раздела применяемости из строк 178–182 файла texts.xlsx.'
		ELSE description
	END,
	is_active = CASE
		WHEN code IN (
			'base_description',
			'technical_characteristics',
			'catalogue_numbers',
			'applicability'
		) THEN true
		ELSE is_active
	END
WHERE code IN (
	'base_description',
	'technical_characteristics',
	'catalogue_numbers',
	'applicability'
);

-- In this database детермальное glass is solar_control. The previous seed used
-- athermal, which is the separate ИК/УФ athermal property.
UPDATE public.card_block_lines AS line
SET
	condition = replace(line.condition::text, '"athermal"', '"solar_control"')::jsonb,
	updated_at = now()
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

WITH source_data(code, params) AS (
	VALUES
		('product_intro', '{"source_range":"17:20","source_rows":[17,18,19,20],"workbook_line":1}'::jsonb),
		('glass_properties', '{"source_range":"21:24","source_rows":[21,22,23,24],"workbook_line":2}'::jsonb),
		('vehicle_applicability', '{"source_range":"25:28","source_rows":[25,26,27,28],"workbook_line":3}'::jsonb),
		('characteristics_match_photos', '{"source_range":"30:33","source_rows":[30,31,32,33],"workbook_line":5}'::jsonb),
		('acoustic_price_warning', '{"source_range":"34:37","source_rows":[34,35,36,37],"workbook_line":6}'::jsonb),
		('acoustic_marking', '{"source_range":"38:41","source_rows":[38,39,40,41],"workbook_line":7}'::jsonb),
		('acoustic_film', '{"source_range":"42:45","source_rows":[42,43,44,45],"workbook_line":8}'::jsonb),
		('acoustic_noise_warning', '{"source_range":"46:49","source_rows":[46,47,48,49],"workbook_line":9}'::jsonb),
		('athermal_agc_explanation', '{"source_range":"54:57","source_rows":[54,55,56,57],"workbook_line":11}'::jsonb),
		('athermal_mgc_explanation', '{"source_range":"54:57","source_rows":[54,55,56,57],"workbook_line":11}'::jsonb),
		('athermal_ng_explanation', '{"source_range":"54:57","source_rows":[54,55,56,57],"workbook_line":11}'::jsonb),
		('athermal_bor_explanation', '{"source_range":"54:57","source_rows":[54,55,56,57],"workbook_line":11}'::jsonb),
		('acoustic_athermal_agc_benefit', '{"source_range":"58:61","source_rows":[58,59,60,61],"workbook_line":12}'::jsonb),
		('acoustic_athermal_mgc_benefit', '{"source_range":"58:61","source_rows":[58,59,60,61],"workbook_line":12}'::jsonb),
		('acoustic_agc_benefit', '{"source_range":"58:61","source_rows":[58,59,60,61],"workbook_line":12}'::jsonb),
		('acoustic_mgc_benefit', '{"source_range":"58:61","source_rows":[58,59,60,61],"workbook_line":12}'::jsonb),
		('athermal_agc_benefit', '{"source_range":"58:61","source_rows":[58,59,60,61],"workbook_line":12}'::jsonb),
		('athermal_mgc_benefit', '{"source_range":"58:61","source_rows":[58,59,60,61],"workbook_line":12}'::jsonb)
)
UPDATE public.card_block_lines AS line
SET
	params = line.params || source.params,
	updated_at = now()
FROM public.card_blocks AS block
JOIN source_data AS source ON true
WHERE block.id = line.card_block_id
	AND block.code = 'base_description'
	AND line.code = source.code;

WITH line_data (
	block_code,
	code,
	name,
	sort_order,
	text_template,
	renderer_code,
	condition,
	params,
	selection_group,
	priority,
	is_active
) AS (
	VALUES
		('technical_characteristics', 'technical_heading', 'Заголовок технических характеристик', 100, 'Технические характеристики:', NULL, '{}'::jsonb, '{"source_range":"63:66","workbook_line":1}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'glass_type', 'Тип автостекла', 200, '', 'glass_type', '{}'::jsonb, '{"source_range":"67:70","workbook_line":2}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'installation_side', 'Сторона установки', 300, '', 'installation_side', '{}'::jsonb, '{"source_range":"71:74","workbook_line":3}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'technical_data', 'Изготовление, монтаж и состояние', 400, '', 'technical_data', '{}'::jsonb, '{"source_range":"75:78","workbook_line":4}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'dimensions_weight', 'Размеры и вес', 500, '', 'dimensions_weight', '{}'::jsonb, '{"source_range":"79:82","workbook_line":5}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'brand', 'Бренд стекла', 600, '', 'brand', '{}'::jsonb, '{"source_range":"83:86","workbook_line":6}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'manufacturer', 'Производитель стекла', 700, '', 'manufacturer', '{}'::jsonb, '{"source_range":"87:90","workbook_line":7}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'fittings_heading', 'Заголовок фурнитуры и опций', 900, 'Дополнительное оснащение и оборудование (фурнитура) на данной модели стекла:', NULL, '{}'::jsonb, '{"source_range":"92:95","workbook_line":9}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'silkscreen', 'Шелкография', 1000, '', 'silkscreen', '{}'::jsonb, '{"source_range":"96:99","workbook_line":10}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'sun_strip', 'Солнцезащитная полоса', 1100, '', 'sun_strip', '{}'::jsonb, '{"source_range":"100:103","workbook_line":11}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'sensor_window', 'Окна датчиков дождя и света', 1200, '', 'sensor_window', '{}'::jsonb, '{"source_range":"104:107","workbook_line":12}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'camera_window', 'Окна камер ассистентов', 1300, '', 'camera_window', '{}'::jsonb, '{"source_range":"108:111","workbook_line":13}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'humidity_sensor', 'Датчик запотевания', 1400, '', 'humidity_sensor', '{}'::jsonb, '{"source_range":"112:115","workbook_line":14}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'option_mount', 'Крепления опций и обогрев камеры', 1500, '', 'option_mount', '{}'::jsonb, '{"source_range":"116:119","workbook_line":15}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'mounting_accessories', 'Универсальная скоба и дополнительное крепление', 1600, '', 'mounting_accessories', '{}'::jsonb, '{"source_range":"120:123","workbook_line":16}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'heating', 'Обогрев и разъёмы', 1700, '', 'heating', '{}'::jsonb, '{"source_range":"124:127","workbook_line":17}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'antennas', 'Антенны', 1800, '', 'antennas', '{}'::jsonb, '{"source_range":"128:131","workbook_line":18}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'vin_window', 'Окно VIN', 1900, '', 'vin_window', '{}'::jsonb, '{"source_range":"132:135","workbook_line":19}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'encapsulation', 'Инкапсуляция и молдинги', 2000, '', 'encapsulation', '{}'::jsonb, '{"source_range":"136:139","workbook_line":20}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'glass_change', 'Изменение стекла', 2100, '', 'glass_change', '{}'::jsonb, '{"source_range":"140:143","workbook_line":21}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'certification_heading', 'Заголовок сертификации', 2300, 'Сертификация:', NULL, '{}'::jsonb, '{"source_range":"145:148","workbook_line":23}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'certification_marking', 'Маркировка сертификации', 2400, '', 'certification_marking', '{}'::jsonb, '{"source_range":"149:152","workbook_line":24}'::jsonb, NULL, 100, true),
		('technical_characteristics', 'certification_compliance', 'Соответствие ГОСТ и ТР ТС', 2500, '', 'certification_compliance', '{}'::jsonb, '{"source_range":"153:156","workbook_line":25}'::jsonb, NULL, 100, true),
		('catalogue_numbers', 'catalogue_heading', 'Заголовок каталожных номеров', 100, 'Каталожные номера:', NULL, '{}'::jsonb, '{"source_range":"158:161","workbook_line":1}'::jsonb, NULL, 100, true),
		('catalogue_numbers', 'primary_oem_number', 'Основной оригинальный OEM номер', 200, '', 'primary_oem_number', '{}'::jsonb, '{"source_range":"162:165","workbook_line":2}'::jsonb, NULL, 100, true),
		('catalogue_numbers', 'oem_cross_numbers', 'Оригинальные кросс-номера', 300, '', 'oem_cross_numbers', '{}'::jsonb, '{"source_range":"166:169","workbook_line":3}'::jsonb, NULL, 100, true),
		('catalogue_numbers', 'oem_number_variants', 'Варианты написания OEM номеров', 400, '', 'oem_number_variants', '{}'::jsonb, '{"source_range":"170:173","workbook_line":4}'::jsonb, NULL, 100, true),
		('catalogue_numbers', 'manufacturer_articles', 'Еврокод и артикулы производителей', 500, '', 'manufacturer_articles', '{}'::jsonb, '{"source_range":"174:177","workbook_line":5}'::jsonb, NULL, 100, true),
		('applicability', 'applicability_heading', 'Заголовок применяемости', 100, 'Применяемость:', NULL, '{}'::jsonb, '{"source_range":"179:182","workbook_line":1}'::jsonb, NULL, 100, true)
)
INSERT INTO public.card_block_lines (
	card_block_id,
	code,
	name,
	sort_order,
	text_template,
	renderer_code,
	condition,
	params,
	selection_group,
	priority,
	is_active
)
SELECT
	block.id,
	line.code,
	line.name,
	line.sort_order,
	line.text_template,
	line.renderer_code,
	line.condition,
	line.params,
	line.selection_group,
	line.priority,
	line.is_active
FROM line_data AS line
JOIN public.card_blocks AS block
	ON block.code = line.block_code
ON CONFLICT (card_block_id, code) DO UPDATE
SET
	name = EXCLUDED.name,
	sort_order = EXCLUDED.sort_order,
	text_template = EXCLUDED.text_template,
	renderer_code = EXCLUDED.renderer_code,
	condition = EXCLUDED.condition,
	params = EXCLUDED.params,
	selection_group = EXCLUDED.selection_group,
	priority = EXCLUDED.priority,
	is_active = EXCLUDED.is_active;

COMMIT;
