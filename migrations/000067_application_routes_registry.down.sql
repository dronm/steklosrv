BEGIN;

DROP VIEW IF EXISTS public.main_menus_list;

ALTER TABLE public.main_menus
	ADD COLUMN route text;

UPDATE public.main_menus AS menu
SET route = route.name
FROM public.application_routes AS route
WHERE route.id = menu.route_id;

DROP INDEX IF EXISTS public.main_menus_route_id_idx;

ALTER TABLE public.main_menus
	DROP COLUMN route_id;

CREATE INDEX IF NOT EXISTS main_menus_route_idx
	ON public.main_menus(route)
	WHERE route IS NOT NULL AND btrim(route) <> '';
CREATE INDEX IF NOT EXISTS main_menus_route_prefix_idx
	ON public.main_menus(lower(route) text_pattern_ops)
	WHERE route IS NOT NULL AND btrim(route) <> '';

CREATE OR REPLACE VIEW public.main_menus_list AS
SELECT
	menu.id,
	menu.role_id,
	CASE
		WHEN usr.id IS NULL THEN NULL
		ELSE json_build_object(
			'keys', json_build_object('id', usr.id),
			'descr', usr.name
		)
	END AS users_ref,
	CASE
		WHEN parent.id IS NULL THEN NULL
		ELSE json_build_object(
			'keys', json_build_object('id', parent.id),
			'descr', parent.caption
		)
	END AS main_menus_ref,
	menu.caption,
	menu.route,
	menu.icon,
	menu.sort_order,
	menu.is_active,
	menu.created_at,
	menu.updated_at
FROM public.main_menus AS menu
LEFT JOIN public.users AS usr ON usr.id = menu.user_id
LEFT JOIN public.main_menus AS parent ON parent.id = menu.parent_id;

DELETE FROM public.role_permissions
WHERE role_id = 'admin'
	AND permission_code IN (
		'applicationRoute.list',
		'applicationRoute.detail',
		'applicationRoute.update',
		'applicationRoute.sync'
	);

DELETE FROM public.permissions
WHERE code IN (
	'applicationRoute.list',
	'applicationRoute.detail',
	'applicationRoute.update',
	'applicationRoute.sync'
);

DROP TABLE IF EXISTS public.application_routes;
DROP FUNCTION IF EXISTS public.application_routes_set_updated_at();

COMMIT;
