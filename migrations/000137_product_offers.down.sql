BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code LIKE 'productOffer.%';

DELETE FROM public.permissions
WHERE code LIKE 'productOffer.%';

DROP VIEW IF EXISTS public.product_offers_list;
DROP TABLE IF EXISTS public.product_offers;
DROP FUNCTION IF EXISTS public.product_offers_set_updated_at();

COMMIT;
