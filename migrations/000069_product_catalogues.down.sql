BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'productBrand.create',
	'productBrand.list',
	'productBrand.detail',
	'productBrand.update',
	'productBrand.delete',
	'productClass.create',
	'productClass.list',
	'productClass.detail',
	'productClass.update',
	'productClass.delete'
);

DELETE FROM public.permissions
WHERE code IN (
	'productBrand.create',
	'productBrand.list',
	'productBrand.detail',
	'productBrand.update',
	'productBrand.delete',
	'productClass.create',
	'productClass.list',
	'productClass.detail',
	'productClass.update',
	'productClass.delete'
);

DROP TABLE IF EXISTS public.product_classes;
DROP TABLE IF EXISTS public.product_brands;

COMMIT;
