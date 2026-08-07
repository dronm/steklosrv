BEGIN;

CREATE TABLE public.application_routes (
	id serial PRIMARY KEY,
	name text NOT NULL,
	path text NOT NULL,
	descr text NOT NULL,
	section text NOT NULL DEFAULT 'Формы',
	icon text,
	menu_available boolean NOT NULL DEFAULT false,
	is_active boolean NOT NULL DEFAULT true,
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),
	CONSTRAINT application_routes_name_key UNIQUE (name),
	CONSTRAINT application_routes_name_check CHECK (btrim(name) <> ''),
	CONSTRAINT application_routes_descr_check CHECK (btrim(descr) <> ''),
	CONSTRAINT application_routes_section_check CHECK (btrim(section) <> '')
);

CREATE INDEX application_routes_section_descr_idx
	ON public.application_routes(section, descr, id);
CREATE INDEX application_routes_name_prefix_idx
	ON public.application_routes(lower(name) text_pattern_ops);
CREATE INDEX application_routes_descr_prefix_idx
	ON public.application_routes(lower(descr) text_pattern_ops);
CREATE INDEX application_routes_menu_idx
	ON public.application_routes(menu_available, is_active, section, descr, id);

CREATE OR REPLACE FUNCTION public.application_routes_set_updated_at()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
	NEW.updated_at = now();
	RETURN NEW;
END;
$$;

CREATE TRIGGER application_routes_set_updated_at_trigger
BEFORE UPDATE
ON public.application_routes
FOR EACH ROW
EXECUTE FUNCTION public.application_routes_set_updated_at();

INSERT INTO public.application_routes (
	name,
	path,
	descr,
	section,
	icon,
	menu_available,
	is_active
)
VALUES
	('main', '/', 'Главная', 'Формы', NULL, false, true),
	('catalogueGroups', '/catalogue-groups', 'Группы справочников', 'Справочники', 'pi pi-folder', true, true),
	('catalogueGroupCreate', '/catalogue-groups/new', 'Создание группы справочников', 'Формы', NULL, false, true),
	('catalogueGroupEdit', '/catalogue-groups/:code', 'Редактирование группы справочников', 'Формы', NULL, false, true),
	('catalogueItems', '/catalogue-items', 'Элементы справочников', 'Справочники', 'pi pi-list', true, true),
	('catalogueItemCreate', '/catalogue-items/new', 'Создание элемента справочника', 'Формы', NULL, false, true),
	('catalogueItemEdit', '/catalogue-items/:group_code/:item_code', 'Редактирование элемента справочника', 'Формы', NULL, false, true),
	('mainMenuConstructor', '/main-menu-constructor', 'Конструктор меню', 'Формы', 'pi pi-sitemap', true, true),
	('applicationRoutes', '/application-routes', 'Все формы', 'Формы', 'pi pi-th-large', true, true),
	('marketPlaces', '/marketplaces', 'Маркетплейсы', 'Справочники', 'pi pi-shopping-cart', true, true),
	('marketPlaceCreate', '/marketplaces/new', 'Создание маркетплейса', 'Формы', NULL, false, true),
	('marketPlaceEdit', '/marketplaces/:code', 'Редактирование маркетплейса', 'Формы', NULL, false, true),
	('marketPlaceTemplates', '/marketplace-templates', 'Шаблоны маркетплейсов', 'Справочники', 'pi pi-file-edit', true, true),
	('marketPlaceTemplateCreate', '/marketplace-templates/new', 'Создание шаблона маркетплейса', 'Формы', NULL, false, true),
	('marketPlaceTemplateEdit', '/marketplace-templates/:code', 'Редактирование шаблона маркетплейса', 'Формы', NULL, false, true),
	('popularityTypes', '/popularity-types', 'Типы популярности', 'Справочники', 'pi pi-star', true, true),
	('popularityTypeCreate', '/popularity-types/new', 'Создание типа популярности', 'Формы', NULL, false, true),
	('popularityTypeEdit', '/popularity-types/:id', 'Редактирование типа популярности', 'Формы', NULL, false, true),
	('products', '/products', 'Товары', 'Документы', 'pi pi-box', true, true),
	('productEdit', '/products/:id', 'Карточка товара', 'Формы', NULL, false, true),
	('productAgcItems', '/product-agc', 'Стекла AGC', 'Документы', 'pi pi-table', true, true),
	('productAgcEdit', '/product-agc/:agc_code', 'Карточка стекла AGC', 'Формы', NULL, false, true),
	('productParsers', '/product-parsers', 'Парсеры товаров', 'Формы', 'pi pi-cog', true, true),
	('productParserCreate', '/product-parsers/new', 'Создание парсера товаров', 'Формы', NULL, false, true),
	('productParserEdit', '/product-parsers/:id', 'Редактирование парсера товаров', 'Формы', NULL, false, true),
	('productParserStats', '/product-parser-stats', 'Статистика парсеров', 'Отчеты', 'pi pi-chart-bar', true, true),
	('productParserStatView', '/product-parser-stats/:id', 'Просмотр статистики парсера', 'Отчеты', NULL, false, true),
	('textBlocks', '/text-blocks', 'Текстовые блоки', 'Справочники', 'pi pi-align-left', true, true),
	('textBlockCreate', '/text-blocks/new', 'Создание текстового блока', 'Формы', NULL, false, true),
	('textBlockEdit', '/text-blocks/:code', 'Редактирование текстового блока', 'Формы', NULL, false, true),
	('users', '/users', 'Пользователи', 'Справочники', 'pi pi-users', true, true),
	('userCreate', '/users/new', 'Создание пользователя', 'Формы', NULL, false, true),
	('userEdit', '/users/:id', 'Редактирование пользователя', 'Формы', NULL, false, true),
	('vehicleBodyDoors', '/vehicle-body-doors', 'Количество дверей кузова', 'Справочники', 'pi pi-list', true, true),
	('vehicleBodyDoorCreate', '/vehicle-body-doors/new', 'Создание значения количества дверей', 'Формы', NULL, false, true),
	('vehicleBodyDoorEdit', '/vehicle-body-doors/:id', 'Редактирование количества дверей', 'Формы', NULL, false, true),
	('vehicleBodyNames', '/vehicle-body-names', 'Названия кузовов', 'Справочники', 'pi pi-car', true, true),
	('vehicleBodyNameCreate', '/vehicle-body-names/new', 'Создание названия кузова', 'Формы', NULL, false, true),
	('vehicleBodyNameEdit', '/vehicle-body-names/:id', 'Редактирование названия кузова', 'Формы', NULL, false, true),
	('vehicleBodyTypes', '/vehicle-body-types', 'Типы кузовов', 'Справочники', 'pi pi-car', true, true),
	('vehicleBodyTypeCreate', '/vehicle-body-types/new', 'Создание типа кузова', 'Формы', NULL, false, true),
	('vehicleBodyTypeEdit', '/vehicle-body-types/:id', 'Редактирование типа кузова', 'Формы', NULL, false, true),
	('vehicleBrands', '/vehicle-brands', 'Марки автомобилей', 'Справочники', 'pi pi-car', true, true),
	('vehicleBrandCreate', '/vehicle-brands/new', 'Создание марки автомобиля', 'Формы', NULL, false, true),
	('vehicleBrandEdit', '/vehicle-brands/:id', 'Редактирование марки автомобиля', 'Формы', NULL, false, true),
	('vehicleGroups', '/vehicle-groups', 'Группы автомобилей', 'Справочники', 'pi pi-sitemap', true, true),
	('vehicleGroupCreate', '/vehicle-groups/new', 'Создание группы автомобилей', 'Формы', NULL, false, true),
	('vehicleGroupEdit', '/vehicle-groups/:id', 'Редактирование группы автомобилей', 'Формы', NULL, false, true),
	('vehicleGroupVehicleCreate', '/vehicle-groups/:group_id/vehicles/new', 'Добавление автомобиля в группу', 'Формы', NULL, false, true),
	('vehicleGroupVehicleEdit', '/vehicle-groups/:group_id/vehicles/:vehicle_id', 'Редактирование автомобиля в группе', 'Формы', NULL, false, true),
	('vehicleModels', '/vehicle-models', 'Модели автомобилей', 'Справочники', 'pi pi-car', true, true),
	('vehicleModelCreate', '/vehicle-models/new', 'Создание модели автомобиля', 'Формы', NULL, false, true),
	('vehicleModelEdit', '/vehicle-models/:id', 'Редактирование модели автомобиля', 'Формы', NULL, false, true),
	('vehicleModelGenerations', '/vehicle-model-generations', 'Поколения моделей автомобилей', 'Справочники', 'pi pi-car', true, true),
	('vehicleModelGenerationCreate', '/vehicle-model-generations/new', 'Создание поколения модели', 'Формы', NULL, false, true),
	('vehicleModelGenerationEdit', '/vehicle-model-generations/:id', 'Редактирование поколения модели', 'Формы', NULL, false, true),
	('vehiclePriceCategories', '/vehicle-price-categories', 'Ценовые категории автомобилей', 'Справочники', 'pi pi-tags', true, true),
	('vehiclePriceCategoryCreate', '/vehicle-price-categories/new', 'Создание ценовой категории', 'Формы', NULL, false, true),
	('vehiclePriceCategoryEdit', '/vehicle-price-categories/:id', 'Редактирование ценовой категории', 'Формы', NULL, false, true),
	('vehicleTypes', '/vehicle-types', 'Типы автомобилей', 'Справочники', 'pi pi-car', true, true),
	('vehicleTypeCreate', '/vehicle-types/new', 'Создание типа автомобиля', 'Формы', NULL, false, true),
	('vehicleTypeEdit', '/vehicle-types/:id', 'Редактирование типа автомобиля', 'Формы', NULL, false, true)
ON CONFLICT (name) DO UPDATE
SET
	path = EXCLUDED.path,
	menu_available = EXCLUDED.menu_available,
	is_active = true;

-- Preserve any custom route names already used by menu items.
INSERT INTO public.application_routes (
	name,
	path,
	descr,
	section,
	menu_available,
	is_active
)
SELECT DISTINCT
	btrim(menu.route),
	'',
	btrim(menu.route),
	'Формы',
	true,
	true
FROM public.main_menus AS menu
WHERE menu.route IS NOT NULL
	AND btrim(menu.route) <> ''
ON CONFLICT (name) DO NOTHING;

DROP VIEW IF EXISTS public.main_menus_list;

ALTER TABLE public.main_menus
	ADD COLUMN route_id int REFERENCES public.application_routes(id) ON DELETE RESTRICT;

UPDATE public.main_menus AS menu
SET route_id = route.id
FROM public.application_routes AS route
WHERE route.name = btrim(menu.route)
	AND menu.route IS NOT NULL
	AND btrim(menu.route) <> '';

ALTER TABLE public.main_menus
	DROP COLUMN route;

CREATE INDEX main_menus_route_id_idx
	ON public.main_menus(route_id)
	WHERE route_id IS NOT NULL;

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
	CASE
		WHEN route.id IS NULL THEN NULL
		ELSE json_build_object(
			'keys', json_build_object('id', route.id),
			'descr', route.descr
		)
	END AS application_routes_ref,
	route.name AS route_name,
	menu.caption,
	menu.icon,
	menu.sort_order,
	menu.is_active,
	menu.created_at,
	menu.updated_at
FROM public.main_menus AS menu
LEFT JOIN public.users AS usr ON usr.id = menu.user_id
LEFT JOIN public.main_menus AS parent ON parent.id = menu.parent_id
LEFT JOIN public.application_routes AS route ON route.id = menu.route_id;

INSERT INTO public.permissions (code, description)
VALUES
	('applicationRoute.list', 'List application routes'),
	('applicationRoute.detail', 'View application route'),
	('applicationRoute.update', 'Update application route metadata'),
	('applicationRoute.sync', 'Synchronize application route manifest')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.role_permissions (role_id, permission_code)
VALUES
	('admin', 'applicationRoute.list'),
	('admin', 'applicationRoute.detail'),
	('admin', 'applicationRoute.update'),
	('admin', 'applicationRoute.sync')
ON CONFLICT DO NOTHING;

COMMIT;
