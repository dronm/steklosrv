BEGIN;

ALTER TABLE public.products
	ADD CONSTRAINT products_glass_color_code_fkey
	FOREIGN KEY (glass_color_code)
	REFERENCES public.glass_colors(code);

INSERT INTO public.permissions (
	code,
	description
)
VALUES
	('glassColor.create', 'Create glass colors'),
	('glassColor.list', 'List glass colors'),
	('glassColor.detail', 'View a glass color'),
	('glassColor.update', 'Update a glass color'),
	('glassColor.delete', 'Delete a glass color'),
	('glassChange.create', 'Create glass changes'),
	('glassChange.list', 'List glass changes'),
	('glassChange.detail', 'View a glass change'),
	('glassChange.update', 'Update a glass change'),
	('glassChange.delete', 'Delete a glass change'),
	('glassFeature.create', 'Create glass features'),
	('glassFeature.list', 'List glass features'),
	('glassFeature.detail', 'View a glass feature'),
	('glassFeature.update', 'Update a glass feature'),
	('glassFeature.delete', 'Delete a glass feature')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.role_permissions (
	role_id,
	permission_code
)
SELECT
	'admin',
	p.code
FROM public.permissions AS p
WHERE p.code IN (
	'glassColor.create',
	'glassColor.list',
	'glassColor.detail',
	'glassColor.update',
	'glassColor.delete',
	'glassChange.create',
	'glassChange.list',
	'glassChange.detail',
	'glassChange.update',
	'glassChange.delete',
	'glassFeature.create',
	'glassFeature.list',
	'glassFeature.detail',
	'glassFeature.update',
	'glassFeature.delete'
)
ON CONFLICT DO NOTHING;

COMMIT;
