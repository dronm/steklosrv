BEGIN;

INSERT INTO public.card_templates (
	code,
	name,
	description,
	marketplace_code,
	product_kind_id,
	is_active
)
VALUES
	(
		'windscreen_avito_ru',
		'Ветровое стекло — Avito',
		'Карточка ветрового стекла для Avito. Начальные правила перенесены из файла texts.xlsx.',
		'avito',
		(SELECT id FROM public.product_kinds WHERE code = 'windshield'),
		true
	),
	(
		'windscreen_drom_ru',
		'Ветровое стекло — Drom',
		'Карточка ветрового стекла для Drom. Начальные правила перенесены из файла texts.xlsx.',
		'drom',
		(SELECT id FROM public.product_kinds WHERE code = 'windshield'),
		true
	),
	(
		'windscreen_ozon_ru',
		'Ветровое стекло — Ozon',
		'Заготовка карточки ветрового стекла для Ozon. В исходном файле правила Ozon пока не заполнены.',
		'ozon',
		(SELECT id FROM public.product_kinds WHERE code = 'windshield'),
		false
	)
ON CONFLICT (code) DO UPDATE
SET
	name = EXCLUDED.name,
	description = EXCLUDED.description,
	marketplace_code = EXCLUDED.marketplace_code,
	product_kind_id = EXCLUDED.product_kind_id,
	is_active = EXCLUDED.is_active;

INSERT INTO public.card_blocks (
	code,
	name,
	description,
	is_active
)
VALUES
	(
		'marketplace_title_avito',
		'Заголовок Avito',
		'В исходном файле есть название раздела, но правила формирования заголовка ещё не заполнены.',
		false
	),
	(
		'marketplace_title_drom',
		'Заголовок Drom',
		'В исходном файле есть название раздела, но правила формирования заголовка ещё не заполнены.',
		false
	),
	(
		'marketplace_title_ozon',
		'Заголовок Ozon',
		'Заготовка для правил Ozon; в исходном файле этот раздел отсутствует.',
		false
	),
	(
		'base_description',
		'Базовое описание',
		'Общее описание товара, применяемость и условные рекламные строки из строк 7–52 файла texts.xlsx.',
		true
	),
	(
		'technical_characteristics',
		'Технические характеристики',
		'Структура технического описания из строк 53–74 файла texts.xlsx.',
		true
	),
	('catalogue_numbers', 'Каталожные номера', 'Раздел присутствует в исходном файле, но правила пока не заполнены.', false),
	('applicability', 'Применяемость', 'Раздел присутствует в исходном файле, но правила пока не заполнены.', false),
	('options', 'Опции', 'Раздел присутствует в исходном файле, но правила пока не заполнены.', false),
	('package_contents', 'Комплектность поставки', 'Раздел присутствует в исходном файле, но правила пока не заполнены.', false),
	('payment', 'Оплата заказа', 'Раздел присутствует в исходном файле, но правила пока не заполнены.', false),
	('delivery', 'Доставка', 'Раздел присутствует в исходном файле, но правила пока не заполнены.', false),
	('warranty_quality', 'Гарантия и качество', 'Раздел присутствует в исходном файле, но правила пока не заполнены.', false),
	('arg', 'ARG', 'Раздел присутствует в исходном файле, но правила пока не заполнены.', false),
	('original_glass', 'Оригинальные Автостёкла', 'Раздел присутствует в исходном файле, но правила пока не заполнены.', false),
	('advertisement', 'Объявление', 'Раздел присутствует в исходном файле, но правила пока не заполнены.', false),
	('work_schedule', 'График работы', 'Раздел присутствует в исходном файле, но правила пока не заполнены.', false)
ON CONFLICT (code) DO UPDATE
SET
	name = EXCLUDED.name,
	description = EXCLUDED.description,
	is_active = EXCLUDED.is_active;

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
		(
			'base_description',
			'product_intro',
			'Тип, производитель и опции стекла',
			100,
			'',
			'product_intro',
			'{}'::jsonb,
			$json${
				"source_rows": [8, 9, 10, 11],
				"glass_type_map": {"A": "Ветровое", "B": "Заднее", "L": "Левое", "R": "Правое"},
				"original_manufacturer_brand_group_ids": [1, 2],
				"option_separator": ";",
				"without_options_text": "без опций"
			}$json$::jsonb,
			NULL,
			100,
			true
		),
		(
			'base_description',
			'glass_properties',
			'Свойства и солнцезащитная полоса',
			200,
			'',
			'glass_properties',
			'{}'::jsonb,
			$json${
				"source_rows": [12, 13, 14, 15],
				"default_color_code": "CL",
				"properties_prefix": "и уникальными свойствами:",
				"line_terminator": ";"
			}$json$::jsonb,
			NULL,
			100,
			true
		),
		(
			'base_description',
			'vehicle_applicability',
			'Применяемость к автомобилям и сторона руля',
			300,
			'',
			'vehicle_applicability',
			'{}'::jsonb,
			$json${
				"source_rows": [16, 17, 18, 19],
				"prefix": "для авто:",
				"analogue_order": "current_group_first",
				"merge_years": "one_interval_per_facelift",
				"merge_regions": "with_world_market_only",
				"steering_text": {"left": "(руль слева)", "right": "(руль справа)", "unknown": ""}
			}$json$::jsonb,
			NULL,
			100,
			true
		),
		(
			'base_description',
			'characteristics_match_photos',
			'Соответствие описанию и фотографиям',
			500,
			'Фактические характеристики указанного автостекла чётко соответствуют заявленным в описании и представленным на фото!',
			NULL,
			'{}'::jsonb,
			'{"source_rows":[21,22,23,24]}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'base_description',
			'acoustic_price_warning',
			'Предупреждение о дешёвой комплектации без акустики',
			600,
			'Будьте внимательны, на рынке много предложений в более дешёвой комплектации без АКУСТИКИ!!!',
			NULL,
			'{"all":[{"field":"product.glass_property","op":"contains","value":"acoustic"},{"field":"product.brand.brand_group_id","op":"in","value":[1,2]}]}'::jsonb,
			'{"source_rows":[25,26,27,28]}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'base_description',
			'acoustic_marking',
			'Маркировка акустического стекла',
			700,
			'В углу под логотипом производителя стекла обязательно должна быть маркировка, указывающая на повышенную шумоизоляцию. Такая маркировка выполнена в виде пиктограммы «ухо со стрелкой» (MGC / AGC Automotive), или слово «Acoustic», либо специальное обозначение производителя (например, SoundScreen у Ford).',
			NULL,
			'{"all":[{"field":"product.glass_property","op":"contains","value":"acoustic"},{"field":"product.brand.brand_group_id","op":"in","value":[1,2]}]}'::jsonb,
			'{"source_rows":[29,30,31,32]}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'base_description',
			'acoustic_film',
			'Описание акустической плёнки',
			800,
			'АКУСТИЧЕСКИЕ стекла имеют специальную пленку между слоями, поглощающую внешние звуки.',
			NULL,
			'{"all":[{"field":"product.glass_property","op":"contains","value":"acoustic"},{"field":"product.brand.brand_group_id","op":"in","value":[1,2]}]}'::jsonb,
			'{"source_rows":[33,34,35,36]}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'base_description',
			'acoustic_noise_warning',
			'Предупреждение о потере шумоизоляции',
			900,
			'Не попадитесь на дешёвый обман, потеря в шумоизоляции стекла на 10 дБ ощутима на слух!',
			NULL,
			'{"all":[{"field":"product.glass_property","op":"contains","value":"acoustic"},{"field":"product.brand.brand_group_id","op":"in","value":[1,2]}]}'::jsonb,
			'{"source_rows":[37,38,39,40]}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'base_description',
			'athermal_agc_explanation',
			'Описание атермального стекла AGC',
			1100,
			'Данное автостекло AGC Automotive изготовлено из сертифицированного листового стекла по японской технологии с добавлением оксида железа, целиком прокрашено в своей массе и является детермальным, благодаря  чему защищает салон автомобиля от выгорания, что принципиально и выгодно отличает от стёкол аналогов, изготовленных с использованием окрашенной плёнки, которая не обладает защитными свойствами и заметно снижает светопропускание!',
			NULL,
			'{"all":[{"field":"product.glass_property","op":"contains","value":"athermal"},{"field":"product.brand.code","op":"eq","value":"AGC"}]}'::jsonb,
			'{"source_rows":[45,46,47,48]}'::jsonb,
			'athermal_brand_explanation',
			10,
			true
		),
		(
			'base_description',
			'athermal_mgc_explanation',
			'Описание атермального стекла MGC',
			1100,
			'Данное автостекло MGC Automotive изготовлено из сертифицированного листового стекла по японской технологии с добавлением оксида железа, целиком прокрашено в своей массе и является детермальным, благодаря  чему защищает салон автомобиля от выгорания, что принципиально и выгодно отличает от стёкол аналогов, изготовленных с использованием окрашенной плёнки, которая не обладает защитными свойствами и заметно снижает светопропускание!',
			NULL,
			'{"all":[{"field":"product.glass_property","op":"contains","value":"athermal"},{"field":"product.brand.code","op":"eq","value":"MGC"}]}'::jsonb,
			'{"source_rows":[45,46,47,48]}'::jsonb,
			'athermal_brand_explanation',
			20,
			true
		),
		(
			'base_description',
			'athermal_ng_explanation',
			'Описание атермального стекла NordGlass',
			1100,
			'Данное автостекло марки NordGlass изготовлено из сертифицированного листового стекла по японской технологии с добавлением оксида железа, целиком прокрашено в своей массе и является детермальным, благодаря  чему защищает салон автомобиля от выгорания, что принципиально и выгодно отличает от стёкол аналогов, изготовленных с использованием окрашенной плёнки, которая не обладает защитными свойствами и заметно снижает светопропускание!',
			NULL,
			'{"all":[{"field":"product.glass_property","op":"contains","value":"athermal"},{"field":"product.brand.code","op":"eq","value":"NG"}]}'::jsonb,
			'{"source_rows":[45,46,47,48]}'::jsonb,
			'athermal_brand_explanation',
			30,
			true
		),
		(
			'base_description',
			'athermal_bor_explanation',
			'Описание атермального стекла БОР',
			1100,
			'Данное автостекло марки БОР изготовлено из сертифицированного листового стекла по японской технологии с добавлением оксида железа, целиком прокрашено в своей массе и является детермальным, благодаря  чему защищает салон автомобиля от выгорания, что принципиально и выгодно отличает от стёкол аналогов, изготовленных с использованием окрашенной плёнки, которая не обладает защитными свойствами и заметно снижает светопропускание!',
			NULL,
			'{"all":[{"field":"product.glass_property","op":"contains","value":"athermal"},{"field":"product.brand.code","op":"eq","value":"БОР"}]}'::jsonb,
			'{"source_rows":[45,46,47,48]}'::jsonb,
			'athermal_brand_explanation',
			40,
			true
		),
		(
			'base_description',
			'acoustic_athermal_agc_benefit',
			'Комфорт AGC: акустика и защита от излучения',
			1200,
			'Оригинальные стёкла японского производителя AGC Automotive избавят Вас от лишнего шума и УФ-излучения в салоне и придадут дополнительный комфорт!',
			NULL,
			'{"all":[{"field":"product.glass_property","op":"contains","value":"acoustic"},{"field":"product.glass_property","op":"contains","value":"athermal"},{"field":"product.brand.code","op":"eq","value":"AGC"}]}'::jsonb,
			'{"source_rows":[49,50,51,52]}'::jsonb,
			'comfort_benefit',
			10,
			true
		),
		(
			'base_description',
			'acoustic_athermal_mgc_benefit',
			'Комфорт MGC: акустика и защита от излучения',
			1200,
			'Оригинальные стёкла производителя MGC Automotive (100% японское качество) избавят Вас от лишнего шума и УФ-излучения в салоне и придадут дополнительный комфорт!',
			NULL,
			'{"all":[{"field":"product.glass_property","op":"contains","value":"acoustic"},{"field":"product.glass_property","op":"contains","value":"athermal"},{"field":"product.brand.code","op":"eq","value":"MGC"}]}'::jsonb,
			'{"source_rows":[49,50,51,52]}'::jsonb,
			'comfort_benefit',
			20,
			true
		),
		(
			'base_description',
			'acoustic_agc_benefit',
			'Комфорт AGC: акустика',
			1200,
			'Оригинальные стёкла японского производителя AGC Automotive избавят Вас от лишнего шума в салоне и придадут дополнительный комфорт!',
			NULL,
			'{"all":[{"field":"product.glass_property","op":"contains","value":"acoustic"},{"field":"product.brand.code","op":"eq","value":"AGC"}]}'::jsonb,
			'{"source_rows":[49,50,51,52]}'::jsonb,
			'comfort_benefit',
			30,
			true
		),
		(
			'base_description',
			'acoustic_mgc_benefit',
			'Комфорт MGC: акустика',
			1200,
			'Оригинальные стёкла производителя MGC Automotive (100% японское качество) избавят Вас от лишнего шума в салоне и придадут дополнительный комфорт!',
			NULL,
			'{"all":[{"field":"product.glass_property","op":"contains","value":"acoustic"},{"field":"product.brand.code","op":"eq","value":"MGC"}]}'::jsonb,
			'{"source_rows":[49,50,51,52]}'::jsonb,
			'comfort_benefit',
			40,
			true
		),
		(
			'base_description',
			'athermal_agc_benefit',
			'Комфорт AGC: защита от излучения',
			1200,
			'Оригинальные стёкла японского производителя AGC Automotive защитят Вас в салоне машины от лишнего УФ-излучения (задержат до 99% лучей типов UVA и UVB) и придадут дополнительный комфорт!',
			NULL,
			'{"all":[{"field":"product.glass_property","op":"contains","value":"athermal"},{"field":"product.brand.code","op":"eq","value":"AGC"}]}'::jsonb,
			'{"source_rows":[49,50,51,52]}'::jsonb,
			'comfort_benefit',
			50,
			true
		),
		(
			'base_description',
			'athermal_mgc_benefit',
			'Комфорт MGC: защита от излучения',
			1200,
			'Оригинальные стёкла производителя MGC Automotive (100% японское качество) защитят Вас в салоне машины от лишнего УФ-излучения (задержат до 99% лучей типов UVA и UVB) и придадут дополнительный комфорт!',
			NULL,
			'{"all":[{"field":"product.glass_property","op":"contains","value":"athermal"},{"field":"product.brand.code","op":"eq","value":"MGC"}]}'::jsonb,
			'{"source_rows":[49,50,51,52]}'::jsonb,
			'comfort_benefit',
			60,
			true
		),
		(
			'technical_characteristics',
			'technical_heading',
			'Заголовок технических характеристик',
			100,
			'Технические характеристики:',
			NULL,
			'{}'::jsonb,
			'{"source_rows":[54,55,56,57]}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'technical_characteristics',
			'glass_type',
			'Тип автостекла',
			200,
			'Тип автостекла: {{ value }};',
			'glass_type',
			'{}'::jsonb,
			'{"source_rows":[58,59,60,61]}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'technical_characteristics',
			'installation_side',
			'Сторона установки',
			300,
			'Сторона установки: {{ value }}.',
			'installation_side',
			'{}'::jsonb,
			'{"source_rows":[62,63,64,65],"type_map":{"A":"спереди","B":"сзади","L":"слева","R":"справа"}}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'technical_characteristics',
			'technical_data',
			'Технические данные, фурнитура и сертификация',
			400,
			E'Технические данные:\n{{ value }}',
			'technical_data',
			'{}'::jsonb,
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
			}$json$::jsonb,
			NULL,
			100,
			true
		)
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

WITH title_layout(template_code, block_code) AS (
	VALUES
		('windscreen_avito_ru', 'marketplace_title_avito'),
		('windscreen_drom_ru', 'marketplace_title_drom'),
		('windscreen_ozon_ru', 'marketplace_title_ozon')
)
INSERT INTO public.card_template_blocks (
	card_template_id,
	card_block_id,
	output_field,
	sort_order,
	separator_before
)
SELECT
	template.id,
	block.id,
	'title',
	10,
	''
FROM title_layout AS layout
JOIN public.card_templates AS template
	ON template.code = layout.template_code
JOIN public.card_blocks AS block
	ON block.code = layout.block_code
ON CONFLICT (card_template_id, card_block_id) DO UPDATE
SET
	output_field = EXCLUDED.output_field,
	sort_order = EXCLUDED.sort_order,
	separator_before = EXCLUDED.separator_before;

WITH description_layout(block_code, sort_order, separator_before) AS (
	VALUES
		('base_description', 100, ''),
		('technical_characteristics', 200, E'\n\n'),
		('catalogue_numbers', 300, E'\n\n'),
		('applicability', 400, E'\n\n'),
		('options', 500, E'\n\n'),
		('package_contents', 600, E'\n\n'),
		('payment', 700, E'\n\n'),
		('delivery', 800, E'\n\n'),
		('warranty_quality', 900, E'\n\n'),
		('arg', 1000, E'\n\n'),
		('original_glass', 1100, E'\n\n'),
		('advertisement', 1200, E'\n\n'),
		('work_schedule', 1300, E'\n\n')
), seeded_templates AS (
	SELECT id
	FROM public.card_templates
	WHERE code IN (
		'windscreen_avito_ru',
		'windscreen_drom_ru',
		'windscreen_ozon_ru'
	)
)
INSERT INTO public.card_template_blocks (
	card_template_id,
	card_block_id,
	output_field,
	sort_order,
	separator_before
)
SELECT
	template.id,
	block.id,
	'description',
	layout.sort_order,
	layout.separator_before
FROM seeded_templates AS template
CROSS JOIN description_layout AS layout
JOIN public.card_blocks AS block
	ON block.code = layout.block_code
ON CONFLICT (card_template_id, card_block_id) DO UPDATE
SET
	output_field = EXCLUDED.output_field,
	sort_order = EXCLUDED.sort_order,
	separator_before = EXCLUDED.separator_before;

COMMIT;
