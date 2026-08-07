BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'originalManufacture.create',
	'originalManufacture.list',
	'originalManufacture.detail',
	'originalManufacture.update',
	'originalManufacture.delete'
);

DELETE FROM public.permissions
WHERE code IN (
	'originalManufacture.create',
	'originalManufacture.list',
	'originalManufacture.detail',
	'originalManufacture.update',
	'originalManufacture.delete'
);

DROP TABLE IF EXISTS public.original_manufactures;

COMMIT;
