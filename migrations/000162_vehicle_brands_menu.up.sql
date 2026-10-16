BEGIN;

-- Keep the established collection and detail routes available in the form registry.
INSERT INTO public.application_routes(name, path, descr, section, icon, menu_available, is_active)
VALUES
	('vehicleBrands', '/vehicle-brands', 'Марки автомобилей', 'Справочники', 'pi pi-car', true, true),
	('vehicleBrandCreate', '/vehicle-brands/new', 'Создание марки автомобиля', 'Формы', NULL, false, true),
	('vehicleBrandEdit', '/vehicle-brands/:id', 'Редактирование марки автомобиля', 'Формы', NULL, false, true)
ON CONFLICT (name) DO UPDATE
SET path = EXCLUDED.path,
	menu_available = EXCLUDED.menu_available;

-- The old initial menu seed only ran for an entirely empty admin menu. Repair
-- existing role/user menus without granting permissions or duplicating links.
-- An inactive existing link is preserved as an explicit menu configuration.
WITH RECURSIVE visible_menu AS (
	SELECT menu.*
	FROM public.main_menus AS menu
	LEFT JOIN public.application_routes AS route ON route.id = menu.route_id
	WHERE menu.parent_id IS NULL
		AND menu.is_active
		AND (menu.route_id IS NULL OR route.is_active)
	UNION ALL
	SELECT menu.*
	FROM public.main_menus AS menu
	JOIN visible_menu AS parent ON parent.id = menu.parent_id
	LEFT JOIN public.application_routes AS route ON route.id = menu.route_id
	WHERE menu.is_active
		AND (menu.route_id IS NULL OR route.is_active)
), owners AS (
	SELECT DISTINCT root.role_id, root.user_id
	FROM visible_menu AS root
	LEFT JOIN public.users AS usr ON usr.id = root.user_id
	JOIN public.role_permissions AS permission
		ON permission.role_id = COALESCE(root.role_id, usr.role_id)::text
		AND permission.permission_code = 'vehicleBrand.list'
	WHERE root.parent_id IS NULL
)
INSERT INTO public.main_menus(role_id, user_id, parent_id, caption, route_id, icon, sort_order, is_active)
SELECT
	owner.role_id,
	owner.user_id,
	location.parent_id,
	'Марки автомобилей',
	route.id,
	'pi pi-car',
	COALESCE(location.sort_order, (
		SELECT COALESCE(max(menu.sort_order), 0) + 10
		FROM public.main_menus AS menu
		WHERE menu.role_id IS NOT DISTINCT FROM owner.role_id
			AND menu.user_id IS NOT DISTINCT FROM owner.user_id
			AND menu.parent_id IS NULL
	)),
	true
FROM owners AS owner
JOIN public.application_routes AS route ON route.name = 'vehicleBrands'
LEFT JOIN LATERAL (
	SELECT candidate.parent_id, candidate.sort_order
	FROM (
		SELECT
			menu.parent_id,
			menu.sort_order + 1 AS sort_order,
			CASE peer_route.name
				WHEN 'vehicleGroups' THEN 0
				WHEN 'vehicleModels' THEN 1
				ELSE 3
			END AS priority,
			menu.id
		FROM visible_menu AS menu
		JOIN public.application_routes AS peer_route ON peer_route.id = menu.route_id
		WHERE menu.role_id IS NOT DISTINCT FROM owner.role_id
			AND menu.user_id IS NOT DISTINCT FROM owner.user_id
			AND peer_route.name IN ('vehicleGroups', 'vehicleModels', 'productBrands')
		UNION ALL
		SELECT menu.id, 10, 2, menu.id
		FROM visible_menu AS menu
		WHERE menu.role_id IS NOT DISTINCT FROM owner.role_id
			AND menu.user_id IS NOT DISTINCT FROM owner.user_id
			AND menu.route_id IS NULL
			AND menu.caption = 'Автомобили'
	) AS candidate
	ORDER BY candidate.priority, candidate.id
	LIMIT 1
) AS location ON true
WHERE NOT EXISTS (
	SELECT 1
	FROM public.main_menus AS existing
	JOIN public.application_routes AS existing_route ON existing_route.id = existing.route_id
	WHERE existing.role_id IS NOT DISTINCT FROM owner.role_id
		AND existing.user_id IS NOT DISTINCT FROM owner.user_id
		AND existing_route.name = 'vehicleBrands'
);

COMMIT;
