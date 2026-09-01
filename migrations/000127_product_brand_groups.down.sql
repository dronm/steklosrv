BEGIN;

DELETE FROM role_permissions
WHERE permission_code IN (
	'productBrandGroup.create',
	'productBrandGroup.list',
	'productBrandGroup.detail',
	'productBrandGroup.update',
	'productBrandGroup.delete'
);

DELETE FROM permissions
WHERE code IN (
	'productBrandGroup.create',
	'productBrandGroup.list',
	'productBrandGroup.detail',
	'productBrandGroup.update',
	'productBrandGroup.delete'
);

DROP TABLE IF EXISTS public.product_brand_groups;

COMMIT;
