BEGIN;

DELETE FROM public.permissions
WHERE code = 'mainMenu.routeAutocomplete';

DROP VIEW IF EXISTS public.main_menus_list;
DROP TABLE IF EXISTS public.main_menus CASCADE;
DROP FUNCTION IF EXISTS public.main_menus_validate_parent();
DROP FUNCTION IF EXISTS public.main_menus_cascade_owner();
DROP FUNCTION IF EXISTS public.main_menus_set_updated_at();

COMMIT;
