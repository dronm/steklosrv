BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code = 'mediaSetItem.detail';

DELETE FROM public.permissions
WHERE code = 'mediaSetItem.detail';

DROP VIEW IF EXISTS public.media_set_items_list;

COMMIT;
