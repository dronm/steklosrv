BEGIN;

-- Refresh the producer lookup used by the workbook's brand-display and
-- manufacturer columns. Existing custom attrs are preserved on conflict;
-- rows inserted here are tagged so the down migration can remove only them.
WITH producer_data(item_code, name, marketplace_label, description, sort_order) AS (
	VALUES
		('AGC', 'AGC Automotive', 'AGC Automotive (Япония)', 'БСЗ / AGC Automotive (японское качество) - № 1 в мире по производству автостекла!', 30),
		('БОР', 'БОР', 'БОР (Россия)', 'Борский Стекольный Завод / AGC Automotive (японское качество).', 50),
		('NG', 'NordGlass', 'NordGlass (Европа)', 'AGC Automotive (японское качество) - № 1 в мире по производству автостекла!', 60),
		('Sekurit', 'Saint-Gobain Sekurit', 'Sekurit (Франция)', 'Sekurit Saint-Gobain (европейское качество).', 70),
		('Pilkington', 'Pilkington Glass', 'Pilkington (Англия)', 'Pilkington Glass (европейское качество).', 80),
		('KAC', 'KAC (Korea Autoglass Corporation)', 'KAC (Южная Корея)', 'KAC (Korea Autoglass Corporation - дочернее предприятие AGC Automotive (японское качество) - № 1 в мире по производству автостекла!)', 90),
		('Splintex', 'Splintex', 'Splintex (Бельгия)', 'AGC Automotive (японское качество) - № 1 в мире по производству автостекла!', 100),
		('AP Tech', 'AP Tech (Asahi Pattern Technology)', 'AP Tech (Япония)', 'AGC Automotive (японское качество) - № 1 в мире по производству автостекла!', 110),
		('Asahimas', 'Asahimas', 'Asahimas (Япония)', 'AGC Automotive (японское качество) - № 1 в мире по производству автостекла!', 120),
		('Skoda', 'Skoda', 'Skoda (Чехия)', 'VAG (европейское качество).', 130),
		('FYG', 'Fuyao Glass', 'Fuyao (Китай)', 'Fuyao Glass Industry Group (Китай).', 140),
		('ГАЗ', 'ГАЗ', 'ГАЗ (Россия)', 'Борский Стекольный Завод / AGC Automotive (японское качество).', 150),
		('Lada', 'Lada', 'Lada (Россия)', 'Борский Стекольный Завод / AGC Automotive (японское качество).', 160),
		('УАЗ', 'УАЗ', 'УАЗ (Россия)', 'Борский Стекольный Завод / AGC Automotive (японское качество).', 170),
		('Benson', 'Benson Lamishield', 'Benson (Китай)', 'Dongguan Benson Automobile Glass Co. (Китай).', 180),
		('XYG', 'XYG Automotive Glass', 'XYG (Китай)', 'Xinyi Automobile Glass (Китай).', 200),
		('Temperlite', 'Temperlite', 'Temperlite (Япония)', 'AGC Automotive (японское качество) - № 1 в мире по производству автостекла!', 210),
		('Lamisafe', 'Lamisafe', 'Lamisafe (Япония)', 'AGC Automotive (японское качество) - № 1 в мире по производству автостекла!', 220),
		('MGC', 'MGC Automotive', 'MGC Automotive', 'MGC Automotive (японское качество).', 230),
		('BGW', 'BGW Automotive', 'BGW Automotive', 'MGC Automotive (японское качество).', 240),
		('Vitro', 'Vitro Automotive Glass', 'Vitro (США)', 'Vitro S.A.B. de C.V. (американское качество).', 250),
		('PPG', 'Pittsburgh Plate Glass', 'PPG (США)', 'Vitro S.A.B. de C.V. (американское качество).', 260),
		('PGW', 'Pittsburgh Glass Works', 'PGW (США)', 'Vitro S.A.B. de C.V. (американское качество).', 270),
		('Carlex', 'Carlex', 'Carlex (США)', 'Carlex Glass America (США).', 280),
		('Safevue', 'Shatterprufe', 'Shatterprufe (ЮАР)', 'Shatterprufe (ЮАР).', 290),
		('Armourplate', 'Shatterprufe', 'Shatterprufe (ЮАР)', 'Shatterprufe (ЮАР).', 300),
		('Sisecam', 'Sisecam', 'Sisecam (Турция)', 'Şişecam Group (Турция).', 310),
		('Guardian', 'Guardian Automotive', 'Guardian (Испания)', 'Guardian Industries (Испания).', 320),
		('Glavista', 'Glavista', 'Glavista (Испания)', 'Guardian Industries (Испания).', 330),
		('КМК', 'KMK Glass', 'KMK Glass (Россия)', 'KMK-Glass (Россия).', 340),
		('SL', 'Lemson', 'Lemson (Россия)', 'Стекло-Люкс (Россия).', 350),
		('SAT', 'SAT', 'SAT (Россия)', 'SibAutoTrade (Россия).', 360),
		('KDM', 'KDM Glass', 'KDM Glass (Россия)', 'Автолидер (Россия).', 370),
		('Borstek', 'Borstek', 'Borstek (Россия)', 'Борстек (Россия).', 380),
		('ОСС-кант', 'ОСС-кант', 'ОСС-кант (Россия)', 'ОСС-кант (Россия).', 390),
		('BSG', 'BSG (Best Safety Glass)', 'BSG (Китай)', 'BSG Auto Glass Co. (Китай).', 410),
		('StekloLux', 'StekloLux', 'StekloLux (Россия)', 'Стекло-Люкс (Россия).', 420),
		('Spektr', 'Spektr Glass', 'Spektr Glass (Россия)', 'ТПК Спектр (Россия).', 430),
		('Салават', 'Salavat Glass', 'Salavat Glass (Россия)', 'Салаватстекло (Россия).', 440),
		('Olimpia', 'Olimpia AutoGlass', 'Olimpia (Турция)', 'Olimpia Oto Camlari Auto Glass (Турция).', 450),
		('StarGlass', 'StarGlass', 'StarGlass (Испания)', 'StarGlass (Испания).', 470)
)
INSERT INTO public.catalogue_items (
	group_code,
	item_code,
	name,
	description,
	marketplace_label,
	attrs,
	sort_order,
	is_active
)
SELECT
	'producer',
	item_code,
	name,
	description,
	marketplace_label,
	'{"seed_migration":"000143","source_sheet":"Бренды"}'::jsonb,
	sort_order,
	true
FROM producer_data
ON CONFLICT (group_code, item_code) DO UPDATE
SET
	name = EXCLUDED.name,
	description = EXCLUDED.description,
	marketplace_label = EXCLUDED.marketplace_label,
	sort_order = EXCLUDED.sort_order,
	is_active = true,
	updated_at = now();

UPDATE public.catalogue_groups
SET
	source_sheet = 'Бренды',
	source_range = 'A3:K47',
	updated_at = now()
WHERE code = 'producer';

-- Add the explicit unknown/no-mount values present in the workbook lookup
-- tables so those black-text branches are selectable by normalized products.
INSERT INTO public.glass_feature_parameter_values (
	parameter_code,
	code,
	name_short,
	name,
	description,
	sort_order,
	is_active
)
VALUES
	('sensor_shape', 'unknown', '???', 'форма датчика не определена', 'Форма зоны под датчик дождя и света не определена.', 60, true),
	('option_mount_type', 'none', '-', 'без крепежа', 'Крепёж под датчики, камеру и зеркало отсутствует.', 100, true),
	('option_mount_type', 'unknown', '???', 'крепёж не определён', 'Тип крепежа не определён; в описании используется вариант без крепежа.', 110, true),
	('moulding_type', 'unknown', '???', 'тип молдинга не определён', 'Тип молдинга не определён; в описании используются оригинальные молдинги.', 70, true),
	('camera_shape', 'unknown', '???', 'форма зоны под камеру не определена', 'Форма зоны под камеру не определена; в описании используется трапеция.', 90, true)
ON CONFLICT (parameter_code, code) DO UPDATE
SET
	name_short = EXCLUDED.name_short,
	name = EXCLUDED.name,
	description = EXCLUDED.description,
	sort_order = EXCLUDED.sort_order,
	is_active = EXCLUDED.is_active;

-- The workbook has an explicit unknown camera-count branch (??? -> "камеру").
-- Absence of the integer value is its canonical representation, so ADAS
-- products may proceed without a resolved count while known counts remain >= 1.
UPDATE public.glass_feature_parameter_features
SET is_required = false
WHERE parameter_code = 'camera_count'
	AND glass_feature_code = 'adas_camera';

-- Complete the black-text applicability and options rules from the updated
-- workbook. No new red rule is activated here; the two sun-strip fragments
-- already active since migration 000142 remain unchanged for compatibility.
UPDATE public.card_blocks
SET
	description = CASE code
		WHEN 'applicability' THEN 'Применяемость, кузова, ограничения и примечания из строк 178–210 листа Тексты.'
		WHEN 'options' THEN 'Подробные описания заводских опций из строк 211–287 листа Тексты.'
		ELSE description
	END,
	is_active = true
WHERE code IN ('applicability', 'options');

-- The workbook leaves one numbered blank row before each of these lines.
-- renderBlock already inserts its normal line break; this extra separator
-- therefore preserves the visual blank line.
UPDATE public.card_block_lines AS line
SET params = line.params || '{"separator_before":"\n"}'::jsonb
FROM public.card_blocks AS block
WHERE block.id = line.card_block_id
	AND (
		(block.code = 'base_description' AND line.code = 'characteristics_match_photos')
		OR (
			block.code = 'technical_characteristics'
			AND line.code IN ('fittings_heading', 'certification_heading')
		)
	);

-- Workbook line 10 is a conditional blank line between the acoustic warnings
-- and the brand-specific dethermal explanation.
UPDATE public.card_block_lines AS line
SET params = line.params || '{"separator_before":"\n","separator_before_condition":{"field":"product.glass_property","op":"contains","value":"acoustic"}}'::jsonb
FROM public.card_blocks AS block
WHERE block.id = line.card_block_id
	AND block.code = 'base_description'
	AND line.code IN (
		'athermal_agc_explanation',
		'athermal_mgc_explanation',
		'athermal_ng_explanation',
		'athermal_bor_explanation'
	);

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
			'applicability',
			'applicability_heading',
			'Заголовок применяемости',
			100,
			'Применяемость:',
			NULL,
			'{}'::jsonb,
			'{"source_range":"179:182","workbook_line":1}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'applicability',
			'applicability_intro',
			'Вводная строка применяемости',
			200,
			'',
			'applicability_intro',
			'{}'::jsonb,
			'{"source_range":"183:186","workbook_line":2}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'applicability',
			'applicability_vehicles',
			'Модели и кузова автомобилей',
			300,
			'',
			'applicability_vehicles',
			'{}'::jsonb,
			'{"source_range":"187:190","workbook_line":"3-N"}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'applicability',
			'applicability_note_heading',
			'Заголовок примечаний',
			400,
			'Примечание:',
			NULL,
			'{}'::jsonb,
			'{"source_range":"191:194","workbook_line":"N+1"}'::jsonb,
			NULL,
			100,
			true
		),
		-- Workbook line N+2 is intentionally omitted: its decisive OTK/OEM
		-- narrative cells E195, G195, E197, and G197 are red.
		(
			'applicability',
			'applicability_steering',
			'Ограничение по расположению руля',
			600,
			'',
			'applicability_steering',
			'{}'::jsonb,
			'{"source_range":"199:202","workbook_line":"N+3"}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'applicability',
			'applicability_annotations',
			'Отличительные условия подгрупп',
			700,
			'',
			'applicability_annotations',
			'{}'::jsonb,
			'{"source_range":"203:206","workbook_line":"N+4"}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'applicability',
			'applicability_calibration',
			'Предупреждение о калибровке камеры',
			800,
			'',
			'applicability_calibration',
			'{}'::jsonb,
			'{"source_range":"207:210","workbook_line":"N+5"}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'options_heading',
			'Заголовок заводских опций',
			100,
			'Стекло предназначено для комплектаций автомобилей, оборудованных с завода следующими опциями:',
			NULL,
			'{}'::jsonb,
			'{"source_range":"212:215","workbook_line":1}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_light_sensor',
			'Датчик света',
			200,
			$text$- датчик света (автоматическое включение ближнего света фар в тёмное время суток);$text$,
			NULL,
			'{"any":[{"field":"product.features","op":"contains","value":"rain_sensor"},{"field":"product.features","op":"contains","value":"light_sensor"}]}'::jsonb,
			'{"source_range":"216:219","workbook_line":2}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_rain_sensor',
			'Датчик дождя',
			300,
			$text$- датчик дождя (автоматическое включение и регулирование интенсивности (частоты) работы стеклоочистителей (дворников));$text$,
			NULL,
			'{"field":"product.features","op":"contains","value":"rain_sensor"}'::jsonb,
			'{"source_range":"220:223","workbook_line":3}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_humidity_sensor',
			'Датчик запотевания и влажности',
			400,
			$text$- датчик запотевания / влажности (тумана) (автоматическое включение климат-контроля в режим кондиционирования  и обдува ветрового стекла для предотвращения ухудшения видимости из-за повышенной влажности в салоне);$text$,
			NULL,
			'{"field":"product.features","op":"contains","value":"humidity_sensor"}'::jsonb,
			'{"source_range":"224:227","workbook_line":4}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_era_glonass',
			'Датчики тревоги ЭРА-ГЛОНАСС',
			500,
			$text$- датчики тревоги ("ЭРА-ГЛОНАСС") (компоненты системы тревожного оповещения, предназначенной для автоматического обнаружения аварийной ситуации или попытки проникновения, с последующей передачей сигнала бедствия диспетчеру экстренных служб (112), расположены на стекле в специальном месте для лучшего приема сигнала спутников и сотовой связи);$text$,
			NULL,
			'{"field":"product.features","op":"contains","value":"era_glonass_antenna"}'::jsonb,
			'{"source_range":"228:231","workbook_line":5}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_adas_camera',
			'Камера ассистентов',
			600,
			'',
			'option_adas_camera',
			'{"field":"product.features","op":"contains","value":"adas_camera"}'::jsonb,
			'{"source_range":"232:235","workbook_line":6}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_camera_heat',
			'Обогрев камеры ассистентов',
			700,
			$text$- обогрев камеры ассистентов (отогревается область обзора основной камеры ассистентов, отвечающей за безопасность и поддержание дистанции, особенно полезная функция на трассе в зимнее время, когда стекло активно промерзает по периметру);$text$,
			NULL,
			'{"field":"product.features","op":"contains","value":"camera_heat"}'::jsonb,
			'{"source_range":"236:239","workbook_line":7}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_wiper_heat',
			'Обогрев зоны покоя щёток',
			800,
			$text$- обогрев зоны покоя щёток стеклоочистителей ("дворников") (нагревательные элементы, расположенные в нижней части стекла (коричневые нити нагрева в шелкографии), отогревают щётки стеклоочистителей, исключая их обмерзание льдом и поддерживая очищающие резинки в мягком состоянии. Чаще всего включаются автоматически вместе с обогревом заднего стекла);$text$,
			NULL,
			'{"field":"product.features","op":"contains","value":"wiper_heat"}'::jsonb,
			'{"source_range":"240:243","workbook_line":8}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_full_heat_wire',
			'Полный нитевой обогрев',
			900,
			$text$- полный обогрев всего стекла нитевый (вся поверхность лобового стекла прогревается встроенными между слоями триплекса тонкими, почти незаметными зигзагообразными нагревательными нитями, нитевый обогрев эффективнее, чем плёночный, поэтому обеспечивая отличную видимость и комфорт в зимнее время);$text$,
			NULL,
			'{"field":"product.features","op":"contains","value":"full_heat_wire"}'::jsonb,
			'{"source_range":"244:247","workbook_line":9}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_full_heat_film',
			'Полный плёночный обогрев',
			1000,
			$text$- полный обогрев всего стекла плёночный (вся поверхность лобового стекла прогревается прозрачным токопроводящим напылением (плёнкой), нанесённым внутри ветрового стекла между его слоями, обеспечивая максимальную видимость и комфорт в зимнее время);$text$,
			NULL,
			'{"field":"product.features","op":"contains","value":"full_heat_film"}'::jsonb,
			'{"source_range":"248:251","workbook_line":10}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_antenna',
			'Салонная антенна',
			1100,
			$text$- салонная антенна (штатная внутренняя антенна, интегрированная в структуру автостекла, отвечает за усиление сигнала и расположена в области, исключающей экранирование покрытием самого ветрового стекла);$text$,
			NULL,
			'{"any":[{"field":"product.features","op":"contains","value":"antenna"},{"field":"product.features","op":"contains","value":"gps_antenna"},{"field":"product.features","op":"contains","value":"tv_antenna"}]}'::jsonb,
			'{"source_range":"252:255","workbook_line":11}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_solar_control',
			'Детермальное остекление',
			1200,
			$text$- детермальное остекление (дополнительная защита салона от ультрафиолетового излучения благодаря стёклам со специальным покрытием, защищает материалы салона от выцветания/выгорания, исключает "загар водителя" и устраняет блики. Цвет остекления: зеленоватый на большинстве авто или голубой на Мерседесах в комплектации Avantgarde);$text$,
			NULL,
			'{"field":"product.glass_property","op":"contains","value":"solar_control"}'::jsonb,
			'{"source_range":"256:259","workbook_line":12}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_athermal',
			'Атермальное остекление',
			1300,
			$text$- атермальное остекление (повышенный климатический комфорт благодаря стёклам со специальным покрытием, блокирующим инфракрасное и ультрафиолетовое излучения, что летом снижает нагрев салона, нагрузку на кондиционер и расход топлива, а так же защищает салон от выгорания, а зимой дольше сохраняет тепло в салоне и устраняет блики от снега. Цвет остекления: перламутрый ("хамелеон") или голубовато-радужный (авто концерна VAG).);$text$,
			NULL,
			'{"field":"product.glass_property","op":"contains","value":"athermal"}'::jsonb,
			'{"source_range":"260:263","workbook_line":13}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_acoustic',
			'Акустический пакет',
			1400,
			$text$- акустический пакет (дополнительная шумоизоляция салона, повышающая акустический комфорт в автомобиле за счёт использования специальных многослойных ламинированных стёкол (триплекс), включая боковые, создающих дополнительную защиту от внешних шумов до 10 дБ);$text$,
			NULL,
			'{"field":"product.glass_property","op":"contains","value":"acoustic"}'::jsonb,
			'{"source_range":"264:267","workbook_line":14}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_hud',
			'Проекция данных на стекло',
			1500,
			$text$- проекция данных на стекло (Head-Up Display (HUD), отображение ключевых данных приборной панели дополнительно на ветровое стекло прямо перед глазами водителя);$text$,
			NULL,
			'{"field":"product.glass_property","op":"contains","value":"hud"}'::jsonb,
			'{"source_range":"268:271","workbook_line":15}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_sun_strip',
			'Солнцезащитная полоса',
			1600,
			'',
			'option_sun_strip',
			'{}'::jsonb,
			'{"source_range":"272:275","workbook_line":16}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_left_hand_drive',
			'Левостороннее рулевое управление',
			1700,
			$text$- левостороннее рулевое управление (руль в автомобиле расположен слева, ветровое стекло имеет иную форму (отличается вырезом снизу под стеклоочистители) или обратное расположение зоны обогрева щёток стеклоочистителей, не подходит на модели авто с правосторонним рулевым управлением!);$text$,
			NULL,
			'{"field":"product.vehicle_steering_position_code","op":"in","value":["L","LHD"]}'::jsonb,
			'{"source_range":"276:279","workbook_line":17}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_right_hand_drive',
			'Правостороннее рулевое управление',
			1800,
			$text$- правостороннее рулевое управление (руль в автомобиле расположен справа, ветровое стекло в этом случае имеет иную форму (отличается вырезом снизу под стеклоочистители) или обратное расположение зоны обогрева щёток стеклоочистителей, не подходит на модели авто с левосторонним рулевым управлением!);$text$,
			NULL,
			'{"field":"product.vehicle_steering_position_code","op":"in","value":["R","RHD"]}'::jsonb,
			'{"source_range":"280:283","workbook_line":18}'::jsonb,
			NULL,
			100,
			true
		),
		(
			'options',
			'option_vin_window',
			'Окно под VIN-номер',
			1900,
			$text$- окно под VIN-номер (специальное прозрачное «окошко» в шелкографии (черной окантовке) лобового стекла, предназначенное для обзора идентификационного номера автомобиля, чаще всего VIN-номер под лобовым стеклом отсутствует на автомобилях японской сборки).$text$,
			NULL,
			'{"field":"product.features","op":"contains","value":"vin_window"}'::jsonb,
			'{"source_range":"284:287","workbook_line":19}'::jsonb,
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

COMMIT;
