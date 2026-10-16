BEGIN;

-- Seed the site's editable generation configuration from textGenRules.xlsx.
-- Existing marketplace/template/block/line/mapping values are never overwritten.
-- New templates are omitted when any existing site template covers that kind,
-- including an inactive template or a generic template with no product kind.
INSERT INTO public.marketplaces (code, name, description, is_active)
VALUES ('site', 'Сайт', 'Собственный сайт с карточками автостёкол.', true)
ON CONFLICT (code) DO NOTHING;

WITH block_data(code, name, description, is_active) AS (
	VALUES
		('site_glass_title', 'Заголовок стекла', 'Правила не заполнены в строке 10 textGenRules.xlsx.', false),
		('site_base_intro', 'Базовое описание (вводное)', 'Строки 52–63 textGenRules.xlsx; первая часть базового описания.', true),
		('site_base_clarification', 'Базовое описание (уточнение)', 'Строки 65–96 textGenRules.xlsx; характеристики и условные пояснения.', true),
		('site_technical_general', 'Технические характеристики (общее)', 'Строки 98–125 textGenRules.xlsx.', true),
		('site_technical_equipment', 'Технические характеристики (дополнительное оборудование)', 'Строки 127–178 textGenRules.xlsx.', true),
		('site_technical_certification', 'Технические характеристики (сертификация)', 'Строки 180–191 textGenRules.xlsx.', true),
		('site_catalogue_numbers', 'Каталожные номера (сайт)', 'Строки 193–212 textGenRules.xlsx.', true),
		('site_applicability', 'Применяемость (автомобили список)', 'Строки 214–225 textGenRules.xlsx; точная применяемость связанных товаров.', true),
		('site_notes', 'Примечания', 'Строки 226–249 textGenRules.xlsx; качество, руль, особенности и калибровка.', true),
		('site_options', 'Опции (сайт)', 'Строки 251–326 textGenRules.xlsx.', true),
		('site_arg', 'ARG (почему выбирают AGC)', 'В строке 364 textGenRules.xlsx указан раздел, но содержание не заполнено.', false),
		('site_original_glass', 'OA (почему выбирают Оригинальные Автостёкла)', 'В строке 367 textGenRules.xlsx указан раздел, но содержание не заполнено.', false),
		('site_delivery', 'Доставка (сайт)', 'В строке 358 textGenRules.xlsx указан раздел, но содержание не заполнено.', false),
		('site_package_contents', 'Комплектность (сайт)', 'Строки 328–339 и текст формулы P336 textGenRules.xlsx. Условие деревянной упаковки не определено.', true),
		('site_important_clarification', 'Уточнение (важно)', 'Условный текст AGC Plug and Play из P336 textGenRules.xlsx.', true),
		('site_warranty_quality', 'Гарантия и качество (сайт)', 'В строке 361 textGenRules.xlsx указан раздел, но содержание не заполнено.', false),
		('site_return_warranty', 'Гарантия возврата', 'Правила отсутствуют в textGenRules.xlsx.', false),
		('site_payment', 'Оплата (сайт)', 'В строке 355 textGenRules.xlsx указан раздел, но содержание не заполнено.', false),
		('site_advertisement', 'Объявление (сайт)', 'В строке 370 textGenRules.xlsx указан раздел, но содержание не заполнено.', false),
		('site_other_glass_variants', 'Другие варианты автостёкол', 'Строка 385 textGenRules.xlsx: создание раздела отложено.', false),
		('site_additional_products', 'Дополнительные товары', 'В строке 373 textGenRules.xlsx указан раздел, но содержание не заполнено.', false),
		('site_legal_footer', 'Правовые документы (подвал)', 'Правила отсутствуют в textGenRules.xlsx.', false)
)
INSERT INTO public.card_blocks (code, name, description, is_active)
SELECT code, name, description, is_active
FROM block_data
ON CONFLICT (code) DO NOTHING;

-- Copy only recognized line codes into explicit worksheet sections. The current
-- text, condition, activity, renderer, priority and selection group are retained.
-- Unknown custom lines remain on their existing blocks for explicit GUI mapping.
WITH copy_data(source_block, target_block, line_code, provenance) AS (
	VALUES
		('base_description', 'site_base_intro', 'product_intro', '{"source_workbook":"textGenRules.xlsx","source_range":"52:55","source_rows":[52,53,54,55],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_intro', 'glass_properties', '{"source_workbook":"textGenRules.xlsx","source_range":"56:59","source_rows":[56,57,58,59],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_intro', 'vehicle_applicability', '{"source_workbook":"textGenRules.xlsx","source_range":"60:63","source_rows":[60,61,62,63],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_clarification', 'characteristics_match_photos', '{"source_workbook":"textGenRules.xlsx","source_range":"65:68","source_rows":[65,66,67,68],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_clarification', 'acoustic_price_warning', '{"source_workbook":"textGenRules.xlsx","source_range":"69:72","source_rows":[69,70,71,72],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_clarification', 'acoustic_marking', '{"source_workbook":"textGenRules.xlsx","source_range":"73:76","source_rows":[73,74,75,76],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_clarification', 'acoustic_film', '{"source_workbook":"textGenRules.xlsx","source_range":"77:80","source_rows":[77,78,79,80],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_clarification', 'acoustic_noise_warning', '{"source_workbook":"textGenRules.xlsx","source_range":"81:84","source_rows":[81,82,83,84],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_clarification', 'athermal_agc_explanation', '{"source_workbook":"textGenRules.xlsx","source_range":"89:92","source_rows":[89,90,91,92],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_clarification', 'athermal_mgc_explanation', '{"source_workbook":"textGenRules.xlsx","source_range":"89:92","source_rows":[89,90,91,92],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_clarification', 'athermal_ng_explanation', '{"source_workbook":"textGenRules.xlsx","source_range":"89:92","source_rows":[89,90,91,92],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_clarification', 'athermal_bor_explanation', '{"source_workbook":"textGenRules.xlsx","source_range":"89:92","source_rows":[89,90,91,92],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_clarification', 'acoustic_athermal_agc_benefit', '{"source_workbook":"textGenRules.xlsx","source_range":"93:96","source_rows":[93,94,95,96],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_clarification', 'acoustic_athermal_mgc_benefit', '{"source_workbook":"textGenRules.xlsx","source_range":"93:96","source_rows":[93,94,95,96],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_clarification', 'acoustic_agc_benefit', '{"source_workbook":"textGenRules.xlsx","source_range":"93:96","source_rows":[93,94,95,96],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_clarification', 'acoustic_mgc_benefit', '{"source_workbook":"textGenRules.xlsx","source_range":"93:96","source_rows":[93,94,95,96],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_clarification', 'athermal_agc_benefit', '{"source_workbook":"textGenRules.xlsx","source_range":"93:96","source_rows":[93,94,95,96],"copied_from_block":"base_description"}'::jsonb),
		('base_description', 'site_base_clarification', 'athermal_mgc_benefit', '{"source_workbook":"textGenRules.xlsx","source_range":"93:96","source_rows":[93,94,95,96],"copied_from_block":"base_description"}'::jsonb),
		('technical_characteristics', 'site_technical_general', 'technical_heading', '{"source_workbook":"textGenRules.xlsx","source_range":"98:101","source_rows":[98,99,100,101],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_general', 'glass_type', '{"source_workbook":"textGenRules.xlsx","source_range":"102:105","source_rows":[102,103,104,105],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_general', 'installation_side', '{"source_workbook":"textGenRules.xlsx","source_range":"106:109","source_rows":[106,107,108,109],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_general', 'technical_data', '{"source_workbook":"textGenRules.xlsx","source_range":"110:113","source_rows":[110,111,112,113],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_general', 'dimensions_weight', '{"source_workbook":"textGenRules.xlsx","source_range":"114:117","source_rows":[114,115,116,117],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_general', 'brand', '{"source_workbook":"textGenRules.xlsx","source_range":"118:121","source_rows":[118,119,120,121],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_general', 'manufacturer', '{"source_workbook":"textGenRules.xlsx","source_range":"122:125","source_rows":[122,123,124,125],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_equipment', 'fittings_heading', '{"source_workbook":"textGenRules.xlsx","source_range":"127:130","source_rows":[127,128,129,130],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_equipment', 'silkscreen', '{"source_workbook":"textGenRules.xlsx","source_range":"131:134","source_rows":[131,132,133,134],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_equipment', 'sun_strip', '{"source_workbook":"textGenRules.xlsx","source_range":"135:138","source_rows":[135,136,137,138],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_equipment', 'sensor_window', '{"source_workbook":"textGenRules.xlsx","source_range":"139:142","source_rows":[139,140,141,142],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_equipment', 'camera_window', '{"source_workbook":"textGenRules.xlsx","source_range":"143:146","source_rows":[143,144,145,146],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_equipment', 'humidity_sensor', '{"source_workbook":"textGenRules.xlsx","source_range":"147:150","source_rows":[147,148,149,150],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_equipment', 'option_mount', '{"source_workbook":"textGenRules.xlsx","source_range":"151:154","source_rows":[151,152,153,154],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_equipment', 'mounting_accessories', '{"source_workbook":"textGenRules.xlsx","source_range":"155:158","source_rows":[155,156,157,158],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_equipment', 'heating', '{"source_workbook":"textGenRules.xlsx","source_range":"159:162","source_rows":[159,160,161,162],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_equipment', 'antennas', '{"source_workbook":"textGenRules.xlsx","source_range":"163:166","source_rows":[163,164,165,166],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_equipment', 'vin_window', '{"source_workbook":"textGenRules.xlsx","source_range":"167:170","source_rows":[167,168,169,170],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_equipment', 'encapsulation', '{"source_workbook":"textGenRules.xlsx","source_range":"171:174","source_rows":[171,172,173,174],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_equipment', 'glass_change', '{"source_workbook":"textGenRules.xlsx","source_range":"175:178","source_rows":[175,176,177,178],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_certification', 'certification_heading', '{"source_workbook":"textGenRules.xlsx","source_range":"180:183","source_rows":[180,181,182,183],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_certification', 'certification_marking', '{"source_workbook":"textGenRules.xlsx","source_range":"184:187","source_rows":[184,185,186,187],"copied_from_block":"technical_characteristics"}'::jsonb),
		('technical_characteristics', 'site_technical_certification', 'certification_compliance', '{"source_workbook":"textGenRules.xlsx","source_range":"188:191","source_rows":[188,189,190,191],"copied_from_block":"technical_characteristics"}'::jsonb),
		('catalogue_numbers', 'site_catalogue_numbers', 'catalogue_heading', '{"source_workbook":"textGenRules.xlsx","source_range":"193:196","source_rows":[193,194,195,196],"copied_from_block":"catalogue_numbers"}'::jsonb),
		('catalogue_numbers', 'site_catalogue_numbers', 'primary_oem_number', '{"source_workbook":"textGenRules.xlsx","source_range":"197:200","source_rows":[197,198,199,200],"copied_from_block":"catalogue_numbers"}'::jsonb),
		('catalogue_numbers', 'site_catalogue_numbers', 'oem_cross_numbers', '{"source_workbook":"textGenRules.xlsx","source_range":"201:204","source_rows":[201,202,203,204],"copied_from_block":"catalogue_numbers"}'::jsonb),
		('catalogue_numbers', 'site_catalogue_numbers', 'oem_number_variants', '{"source_workbook":"textGenRules.xlsx","source_range":"205:208","source_rows":[205,206,207,208],"copied_from_block":"catalogue_numbers"}'::jsonb),
		('catalogue_numbers', 'site_catalogue_numbers', 'manufacturer_articles', '{"source_workbook":"textGenRules.xlsx","source_range":"209:212","source_rows":[209,210,211,212],"copied_from_block":"catalogue_numbers"}'::jsonb),
		('applicability', 'site_applicability', 'applicability_heading', '{"source_workbook":"textGenRules.xlsx","source_range":"214:217","source_rows":[214,215,216,217],"copied_from_block":"applicability"}'::jsonb),
		('applicability', 'site_applicability', 'applicability_intro', '{"source_workbook":"textGenRules.xlsx","source_range":"218:221","source_rows":[218,219,220,221],"copied_from_block":"applicability"}'::jsonb),
		('applicability', 'site_applicability', 'applicability_vehicles', '{"source_workbook":"textGenRules.xlsx","source_range":"222:225","source_rows":[222,223,224,225],"copied_from_block":"applicability"}'::jsonb),
		('applicability', 'site_notes', 'applicability_note_heading', '{"source_workbook":"textGenRules.xlsx","source_range":"226:229","source_rows":[226,227,228,229],"copied_from_block":"applicability"}'::jsonb),
		('applicability', 'site_notes', 'applicability_steering', '{"source_workbook":"textGenRules.xlsx","source_range":"234:237","source_rows":[234,235,236,237],"copied_from_block":"applicability"}'::jsonb),
		('applicability', 'site_notes', 'applicability_annotations', '{"source_workbook":"textGenRules.xlsx","source_range":"238:241","source_rows":[238,239,240,241],"copied_from_block":"applicability"}'::jsonb),
		('applicability', 'site_notes', 'applicability_calibration', '{"source_workbook":"textGenRules.xlsx","source_range":"242:245","source_rows":[242,243,244,245],"copied_from_block":"applicability"}'::jsonb),
		('options', 'site_options', 'options_heading', '{"source_workbook":"textGenRules.xlsx","source_range":"251:254","source_rows":[251,252,253,254],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_light_sensor', '{"source_workbook":"textGenRules.xlsx","source_range":"255:258","source_rows":[255,256,257,258],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_rain_sensor', '{"source_workbook":"textGenRules.xlsx","source_range":"259:262","source_rows":[259,260,261,262],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_humidity_sensor', '{"source_workbook":"textGenRules.xlsx","source_range":"263:266","source_rows":[263,264,265,266],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_era_glonass', '{"source_workbook":"textGenRules.xlsx","source_range":"267:270","source_rows":[267,268,269,270],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_adas_camera', '{"source_workbook":"textGenRules.xlsx","source_range":"271:274","source_rows":[271,272,273,274],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_camera_heat', '{"source_workbook":"textGenRules.xlsx","source_range":"275:278","source_rows":[275,276,277,278],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_wiper_heat', '{"source_workbook":"textGenRules.xlsx","source_range":"279:282","source_rows":[279,280,281,282],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_full_heat_wire', '{"source_workbook":"textGenRules.xlsx","source_range":"283:286","source_rows":[283,284,285,286],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_full_heat_film', '{"source_workbook":"textGenRules.xlsx","source_range":"287:290","source_rows":[287,288,289,290],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_antenna', '{"source_workbook":"textGenRules.xlsx","source_range":"291:294","source_rows":[291,292,293,294],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_solar_control', '{"source_workbook":"textGenRules.xlsx","source_range":"295:298","source_rows":[295,296,297,298],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_athermal', '{"source_workbook":"textGenRules.xlsx","source_range":"299:302","source_rows":[299,300,301,302],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_acoustic', '{"source_workbook":"textGenRules.xlsx","source_range":"303:306","source_rows":[303,304,305,306],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_hud', '{"source_workbook":"textGenRules.xlsx","source_range":"307:310","source_rows":[307,308,309,310],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_sun_strip', '{"source_workbook":"textGenRules.xlsx","source_range":"311:314","source_rows":[311,312,313,314],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_left_hand_drive', '{"source_workbook":"textGenRules.xlsx","source_range":"315:318","source_rows":[315,316,317,318],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_right_hand_drive', '{"source_workbook":"textGenRules.xlsx","source_range":"319:322","source_rows":[319,320,321,322],"copied_from_block":"options"}'::jsonb),
		('options', 'site_options', 'option_vin_window', '{"source_workbook":"textGenRules.xlsx","source_range":"323:326","source_rows":[323,324,325,326],"copied_from_block":"options"}'::jsonb)
)
INSERT INTO public.card_block_lines (
	card_block_id, code, name, sort_order, text_template, renderer_code,
	condition, params, selection_group, priority, is_active
)
SELECT
	target.id, line.code, line.name, line.sort_order, line.text_template,
	line.renderer_code, line.condition,
	(line.params - 'source_range' - 'source_rows' - 'source_workbook') || copy_rule.provenance,
	line.selection_group, line.priority, line.is_active
FROM copy_data AS copy_rule
JOIN public.card_blocks AS source ON source.code = copy_rule.source_block
JOIN public.card_block_lines AS line
	ON line.card_block_id = source.id AND line.code = copy_rule.line_code
JOIN public.card_blocks AS target ON target.code = copy_rule.target_block
ON CONFLICT (card_block_id, code) DO NOTHING;

-- Previously omitted but now enabled workbook rules; the empty wooden-packaging
-- condition is kept inactive, so no inclusion claim is inferred from a photo.
WITH line_data (
	block_code, code, name, sort_order, text_template, renderer_code,
	condition, params, is_active
) AS (
	VALUES
		('site_notes', 'applicability_quality_note', 'Качество оригинального стекла или аналога', 500, '', 'applicability_quality_note', '{}'::jsonb, '{"source_workbook":"textGenRules.xlsx","source_range":"230:233"}'::jsonb, true),
		('site_notes', 'applicability_technical_notes', 'Технические особенности', 900, '', 'applicability_technical_notes', '{}'::jsonb, '{"source_workbook":"textGenRules.xlsx","source_range":"246:249"}'::jsonb, true),
		('site_package_contents', 'package_heading', 'Заголовок комплектности', 100, 'Комплектность поставки:', NULL, '{}'::jsonb, '{"source_workbook":"textGenRules.xlsx","source_range":"328:331"}'::jsonb, true),
		('site_package_contents', 'package_glass', 'Тип и количество стекла', 200, '', 'package_glass', '{}'::jsonb, '{"source_workbook":"textGenRules.xlsx","source_range":"332:335"}'::jsonb, true),
		('site_package_contents', 'wooden_packaging', 'Деревянная упаковка (условие не настроено)', 300, 'Упаковка (деревянная тара с резиновым крепежом и мягким упаковочным материалом) – 1 место;', NULL, '{}'::jsonb, '{"source_workbook":"textGenRules.xlsx","source_range":"P336","pending_source":"K4 marketplace packaging inclusion flag is not configured"}'::jsonb, false),
		('site_package_contents', 'certificate', 'Сертификат соответствия', 400, 'Сертификат соответствия – 1 шт.;', NULL, '{}'::jsonb, '{"source_workbook":"textGenRules.xlsx","source_range":"P336"}'::jsonb, true),
		('site_package_contents', 'company_gift', 'Подарок от компании', 500, 'Подарок от компании (очень полезный для автомобилистов) – 1 шт.;', NULL, '{}'::jsonb, '{"source_workbook":"textGenRules.xlsx","source_range":"P336"}'::jsonb, true),
		('site_package_contents', 'financial_documents', 'Финансовые и отчётные документы', 600, 'Финансовые и отчётные документы (для юридических лиц) – 1 к-т.;', NULL, '{}'::jsonb, '{"source_workbook":"textGenRules.xlsx","source_range":"P336"}'::jsonb, true),
		('site_package_contents', 'accompanying_documents', 'Сопроводительные документы', 700, 'Сопроводительные документы – 1 к-т.', NULL, '{}'::jsonb, '{"source_workbook":"textGenRules.xlsx","source_range":"P336"}'::jsonb, true),
		('site_important_clarification', 'important_heading', 'Заголовок важного уточнения AGC', 100, 'Важно!!!', NULL, '{"field":"product.brand.code","op":"eq","value":"AGC"}'::jsonb, '{"source_workbook":"textGenRules.xlsx","source_range":"P336"}'::jsonb, true),
		('site_important_clarification', 'agc_plug_and_play', 'Комплектность стекла AGC Plug and Play', 200, 'Автостёкла оригинального производителя AGC Automotive максимально укомплектованы по принципу Plug and Play (установил и сразу пользуйся), они прямо с завода снабжены всей необходимой фурнитурой (капсулированные молдинги, фишки, разъемы и крепления) в точности, как на оригинальном стекла Вашего автомобиля! Это полностью исключает необходимость мастерам перепаивать разъемы, сохранять молдинги или крепёж, как при установке более дешёвых российских или китайских аналогов.', NULL, '{"field":"product.brand.code","op":"eq","value":"AGC"}'::jsonb, '{"source_workbook":"textGenRules.xlsx","source_range":"P336"}'::jsonb, true)
)
INSERT INTO public.card_block_lines (
	card_block_id, code, name, sort_order, text_template, renderer_code,
	condition, params, selection_group, priority, is_active
)
SELECT
	block.id, line.code, line.name, line.sort_order, line.text_template,
	line.renderer_code, line.condition, line.params, NULL, 100, line.is_active
FROM line_data AS line
JOIN public.card_blocks AS block ON block.code = line.block_code
ON CONFLICT (card_block_id, code) DO NOTHING;

WITH template_data(code, name, kind_code) AS (
	VALUES
		('windshield_site_ru', 'Ветровое стекло — Сайт', 'windshield'),
		('rear_glass_site_ru', 'Заднее стекло — Сайт', 'rear_glass'),
		('side_glass_site_ru', 'Боковое стекло — Сайт', 'side_glass'),
		('other_glass_site_ru', 'Прочее стекло — Сайт', 'other')
)
INSERT INTO public.card_templates (
	code, name, description, marketplace_code, product_kind_id, is_active
)
SELECT
	seed.code, seed.name,
	'Правила карточки собственного сайта из textGenRules.xlsx. Незаполненные разделы выключены.',
	'site', kind.id, true
FROM template_data AS seed
JOIN public.product_kinds AS kind ON kind.code = seed.kind_code
WHERE NOT EXISTS (
	SELECT 1
	FROM public.card_templates AS existing
	WHERE existing.marketplace_code = 'site'
		AND (existing.product_kind_id IS NULL OR existing.product_kind_id = kind.id)
)
ON CONFLICT (code) DO NOTHING;

-- Only the reserved default site templates receive automatic mappings.
-- Existing custom-code templates can attach these blocks through the editor.
WITH template_data(code, kind_code) AS (
	VALUES
		('windshield_site_ru', 'windshield'),
		('rear_glass_site_ru', 'rear_glass'),
		('side_glass_site_ru', 'side_glass'),
		('other_glass_site_ru', 'other')
), block_layout(block_code, sort_order, output_field) AS (
	VALUES
		('site_glass_title', 10, 'title'),
		('site_base_intro', 100, 'description'),
		('site_base_clarification', 110, 'description'),
		('site_technical_general', 200, 'description'),
		('site_technical_equipment', 210, 'description'),
		('site_technical_certification', 220, 'description'),
		('site_catalogue_numbers', 300, 'description'),
		('site_applicability', 400, 'description'),
		('site_notes', 410, 'description'),
		('site_options', 500, 'description'),
		('site_arg', 600, 'description'),
		('site_original_glass', 610, 'description'),
		('site_delivery', 700, 'description'),
		('site_package_contents', 710, 'description'),
		('site_important_clarification', 720, 'description'),
		('site_warranty_quality', 800, 'description'),
		('site_return_warranty', 810, 'description'),
		('site_payment', 900, 'description'),
		('site_advertisement', 910, 'description'),
		('site_other_glass_variants', 1000, 'description'),
		('site_additional_products', 1010, 'description'),
		('site_legal_footer', 1100, 'description')
)
INSERT INTO public.card_template_blocks (
	card_template_id, card_block_id, output_field, sort_order, separator_before
)
SELECT
	template.id, block.id, layout.output_field, layout.sort_order,
	CASE WHEN layout.output_field = 'title' THEN '' ELSE E'\n\n' END
FROM template_data AS seed
JOIN public.product_kinds AS kind ON kind.code = seed.kind_code
JOIN public.card_templates AS template
	ON template.code = seed.code
	AND template.marketplace_code = 'site'
	AND template.product_kind_id = kind.id
CROSS JOIN block_layout AS layout
JOIN public.card_blocks AS block ON block.code = layout.block_code
ON CONFLICT (card_template_id, card_block_id) DO NOTHING;

-- Mapping inserts use the existing revision triggers, which capture the complete
-- final snapshot and mark applicable offers dirty for ordinary regeneration.
COMMIT;
