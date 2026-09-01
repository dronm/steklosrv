BEGIN;

DELETE FROM public.card_templates
WHERE code IN (
	'windscreen_avito_ru',
	'windscreen_drom_ru',
	'windscreen_ozon_ru'
);

DELETE FROM public.card_blocks
WHERE code IN (
	'marketplace_title_avito',
	'marketplace_title_drom',
	'marketplace_title_ozon',
	'base_description',
	'technical_characteristics',
	'catalogue_numbers',
	'applicability',
	'options',
	'package_contents',
	'payment',
	'delivery',
	'warranty_quality',
	'arg',
	'original_glass',
	'advertisement',
	'work_schedule'
);

COMMIT;
