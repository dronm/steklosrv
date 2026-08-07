BEGIN;

DROP INDEX IF EXISTS public.products_product_kind_id_idx;

ALTER TABLE public.products
	DROP COLUMN IF EXISTS product_kind_id;

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'productKind.create',
	'productKind.list',
	'productKind.detail',
	'productKind.update',
	'productKind.delete'
);

DELETE FROM public.permissions
WHERE code IN (
	'productKind.create',
	'productKind.list',
	'productKind.detail',
	'productKind.update',
	'productKind.delete'
);

DROP TABLE IF EXISTS public.product_kinds;

COMMIT;
