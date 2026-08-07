BEGIN;

ALTER TABLE public.products
	DROP CONSTRAINT IF EXISTS products_glass_color_code_fkey;

DELETE FROM public.role_permissions
WHERE permission_code IN (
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
);

DELETE FROM public.permissions
WHERE code IN (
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
);

COMMIT;
