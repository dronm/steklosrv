BEGIN;

CREATE TABLE IF NOT EXISTS public.main_menus (
	id serial PRIMARY KEY,
	role_id role_types,
	user_id int REFERENCES public.users(id) ON DELETE CASCADE,
	parent_id int REFERENCES public.main_menus(id) ON DELETE CASCADE,
	caption text NOT NULL,
	route text,
	icon text,
	sort_order int NOT NULL DEFAULT 0,
	is_active boolean NOT NULL DEFAULT true,
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE public.main_menus
	ADD COLUMN IF NOT EXISTS role_id role_types,
	ADD COLUMN IF NOT EXISTS user_id int REFERENCES public.users(id) ON DELETE CASCADE,
	ADD COLUMN IF NOT EXISTS parent_id int REFERENCES public.main_menus(id) ON DELETE CASCADE,
	ADD COLUMN IF NOT EXISTS caption text,
	ADD COLUMN IF NOT EXISTS route text,
	ADD COLUMN IF NOT EXISTS icon text,
	ADD COLUMN IF NOT EXISTS sort_order int NOT NULL DEFAULT 0,
	ADD COLUMN IF NOT EXISTS is_active boolean NOT NULL DEFAULT true,
	ADD COLUMN IF NOT EXISTS created_at timestamptz NOT NULL DEFAULT now(),
	ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();

DO $$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM information_schema.columns
		WHERE table_schema = 'public'
			AND table_name = 'main_menus'
			AND column_name = 'active'
	) THEN
		UPDATE public.main_menus
		SET is_active = active;

		ALTER TABLE public.main_menus
			DROP COLUMN active;
	END IF;
END;
$$;

ALTER TABLE public.main_menus
	ALTER COLUMN caption SET NOT NULL,
	ALTER COLUMN sort_order SET DEFAULT 0,
	ALTER COLUMN sort_order SET NOT NULL,
	ALTER COLUMN is_active SET DEFAULT true,
	ALTER COLUMN is_active SET NOT NULL;

DO $$
BEGIN
	IF NOT EXISTS (
		SELECT 1
		FROM pg_constraint
		WHERE conrelid = 'public.main_menus'::regclass
			AND conname = 'main_menus_owner_check'
	) THEN
		ALTER TABLE public.main_menus
			ADD CONSTRAINT main_menus_owner_check
			CHECK ((role_id IS NOT NULL) <> (user_id IS NOT NULL));
	END IF;
END;
$$;

CREATE INDEX IF NOT EXISTS main_menus_parent_id_idx
	ON public.main_menus(parent_id);
CREATE INDEX IF NOT EXISTS main_menus_role_tree_idx
	ON public.main_menus(role_id, parent_id, sort_order, id)
	WHERE role_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS main_menus_user_tree_idx
	ON public.main_menus(user_id, parent_id, sort_order, id)
	WHERE user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS main_menus_route_idx
	ON public.main_menus(route)
	WHERE route IS NOT NULL AND btrim(route) <> '';
CREATE INDEX IF NOT EXISTS main_menus_route_prefix_idx
	ON public.main_menus(lower(route) text_pattern_ops)
	WHERE route IS NOT NULL AND btrim(route) <> '';

CREATE OR REPLACE FUNCTION public.main_menus_validate_parent()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
	parent_role_id role_types;
	parent_user_id int;
	cycle_found boolean;
BEGIN
	IF NEW.parent_id IS NULL THEN
		RETURN NEW;
	END IF;

	IF NEW.id IS NOT NULL AND NEW.parent_id = NEW.id THEN
		RAISE EXCEPTION 'main menu item cannot be its own parent' USING ERRCODE = '23514';
	END IF;

	SELECT role_id, user_id
	INTO parent_role_id, parent_user_id
	FROM public.main_menus
	WHERE id = NEW.parent_id;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'main menu parent % does not exist', NEW.parent_id USING ERRCODE = '23503';
	END IF;

	IF parent_role_id IS DISTINCT FROM NEW.role_id
		OR parent_user_id IS DISTINCT FROM NEW.user_id THEN
		RAISE EXCEPTION 'main menu parent must belong to the same role or user' USING ERRCODE = '23514';
	END IF;

	IF NEW.id IS NOT NULL THEN
		WITH RECURSIVE ancestors AS (
			SELECT id, parent_id
			FROM public.main_menus
			WHERE id = NEW.parent_id

			UNION ALL

			SELECT item.id, item.parent_id
			FROM public.main_menus AS item
			JOIN ancestors AS parent ON item.id = parent.parent_id
		)
		SELECT EXISTS (
			SELECT 1
			FROM ancestors
			WHERE id = NEW.id
		)
		INTO cycle_found;

		IF cycle_found THEN
			RAISE EXCEPTION 'main menu parent creates a cycle' USING ERRCODE = '23514';
		END IF;
	END IF;

	RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS main_menus_validate_parent_trigger ON public.main_menus;
CREATE TRIGGER main_menus_validate_parent_trigger
BEFORE INSERT OR UPDATE OF role_id, user_id, parent_id
ON public.main_menus
FOR EACH ROW
EXECUTE FUNCTION public.main_menus_validate_parent();

CREATE OR REPLACE FUNCTION public.main_menus_cascade_owner()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
	IF NEW.role_id IS DISTINCT FROM OLD.role_id
		OR NEW.user_id IS DISTINCT FROM OLD.user_id THEN
		UPDATE public.main_menus
		SET
			role_id = NEW.role_id,
			user_id = NEW.user_id
		WHERE parent_id = NEW.id;
	END IF;

	RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS main_menus_cascade_owner_trigger ON public.main_menus;
CREATE TRIGGER main_menus_cascade_owner_trigger
AFTER UPDATE OF role_id, user_id
ON public.main_menus
FOR EACH ROW
EXECUTE FUNCTION public.main_menus_cascade_owner();

CREATE OR REPLACE FUNCTION public.main_menus_set_updated_at()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
	NEW.updated_at = now();
	RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS main_menus_set_updated_at_trigger ON public.main_menus;
CREATE TRIGGER main_menus_set_updated_at_trigger
BEFORE UPDATE
ON public.main_menus
FOR EACH ROW
EXECUTE FUNCTION public.main_menus_set_updated_at();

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

DO $$
DECLARE
	parsers_id int;
	marketplaces_id int;
	vehicles_id int;
BEGIN
	IF NOT EXISTS (
		SELECT 1
		FROM public.main_menus
		WHERE role_id = 'admin'::role_types
	) THEN
		INSERT INTO public.main_menus (role_id, caption, route, sort_order)
		VALUES ('admin', 'Товары', 'products', 10);

		INSERT INTO public.main_menus (role_id, caption, sort_order)
		VALUES ('admin', 'Парсеры', 20)
		RETURNING id INTO parsers_id;

		INSERT INTO public.main_menus (role_id, parent_id, caption, route, sort_order)
		VALUES
			('admin', parsers_id, 'Список парсеров', 'productParsers', 10),
			('admin', parsers_id, 'Стекла AGC', 'productAgcItems', 20);

		INSERT INTO public.main_menus (role_id, caption, sort_order)
		VALUES ('admin', 'Маркетплейсы', 30)
		RETURNING id INTO marketplaces_id;

		INSERT INTO public.main_menus (role_id, parent_id, caption, route, sort_order)
		VALUES
			('admin', marketplaces_id, 'Маркетплейсы', 'marketPlaces', 10),
			('admin', marketplaces_id, 'Справочники', 'catalogueGroups', 20);

		INSERT INTO public.main_menus (role_id, caption, sort_order)
		VALUES ('admin', 'Автомобили', 40)
		RETURNING id INTO vehicles_id;

		INSERT INTO public.main_menus (role_id, parent_id, caption, route, sort_order)
		VALUES
			('admin', vehicles_id, 'Марки автомобилей', 'vehicleBrands', 10),
			('admin', vehicles_id, 'Группы авто', 'vehicleGroups', 20),
			('admin', vehicles_id, 'Названия кузовов', 'vehicleBodyNames', 30);

		INSERT INTO public.main_menus (role_id, caption, route, sort_order)
		VALUES ('admin', 'Пользователи', 'users', 50);
	END IF;
END;
$$;

INSERT INTO public.permissions (code, description)
VALUES ('mainMenu.routeAutocomplete', 'Autocomplete main menu routes')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.role_permissions (role_id, permission_code)
VALUES ('admin', 'mainMenu.routeAutocomplete')
ON CONFLICT DO NOTHING;

COMMIT;
