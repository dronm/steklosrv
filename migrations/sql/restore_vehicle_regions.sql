BEGIN;

INSERT INTO public.catalogue_groups (
	code,
	name,
	description,
	source_sheet,
	source_range,
	sort_order
)
VALUES (
	'vehicle_region',
	'Регион рынка',
	'Europe/China/North America/Global/Russian market wording.',
	'БД',
	'A468:C474',
	230
)
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.catalogue_items (
	group_code,
	item_code,
	parent_code,
	name,
	short_name,
	description,
	marketplace_label,
	attrs,
	sort_order
)
VALUES
	(
		'vehicle_region',
		'Europe',
		NULL,
		'(из Европы)',
		NULL,
		'(произведена для рынка Европы)',
		NULL,
		'{"source":{"sheet":"БД","row":469,"values":["Europe"," (из Европы)"," (произведена для рынка Европы)"]}}'::jsonb,
		469
	),
	(
		'vehicle_region',
		'China',
		NULL,
		'(из Китая)',
		NULL,
		'(произведена для рынка Китая)',
		NULL,
		'{"source":{"sheet":"БД","row":470,"values":["China"," (из Китая)"," (произведена для рынка Китая)"]}}'::jsonb,
		470
	),
	(
		'vehicle_region',
		'North America',
		NULL,
		'(из Северной Америки)',
		NULL,
		'(произведена для рынка Северной Америки)',
		NULL,
		'{"source":{"sheet":"БД","row":471,"values":["North America"," (из Северной Америки)"," (произведена для рынка Северной Америки)"]}}'::jsonb,
		471
	),
	(
		'vehicle_region',
		'Global',
		NULL,
		'(для мирового рынка)',
		NULL,
		'(произведена для международного рынка)',
		NULL,
		'{"source":{"sheet":"БД","row":472,"values":["Global"," (для мирового рынка)"," (произведена для международного рынка)"]}}'::jsonb,
		472
	),
	(
		'vehicle_region',
		'Russian',
		NULL,
		'(для России)',
		NULL,
		'(произведена для рынка России)',
		NULL,
		'{"source":{"sheet":"БД","row":473,"values":["Russian"," (для России)"," (произведена для рынка России)"]}}'::jsonb,
		473
	)
ON CONFLICT (group_code, item_code) DO NOTHING;

COMMIT;
