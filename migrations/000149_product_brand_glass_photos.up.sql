BEGIN;

CREATE TYPE public.photo_color AS ENUM (
	'clear', 'blue', 'green', 'athermal', 'gray', 'bronze'
);

CREATE TABLE public.product_brand_glass_photos (
	id serial PRIMARY KEY,
	product_brand_id integer NOT NULL
		REFERENCES public.product_brands(id) ON DELETE RESTRICT,
	photo_color public.photo_color NOT NULL,
	is_acoustic boolean NOT NULL DEFAULT false,
	has_hud boolean NOT NULL DEFAULT false,
	has_full_heat_wire boolean NOT NULL DEFAULT false,
	bsz_manufactured boolean NOT NULL DEFAULT false,
	media_asset_id text
		REFERENCES public.media_assets(id) ON DELETE RESTRICT,
	is_active boolean NOT NULL DEFAULT false,
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now()
);

-- BSZ manufacture is descriptive and deliberately does not distinguish photos.
CREATE UNIQUE INDEX product_brand_glass_photos_options_uidx
	ON public.product_brand_glass_photos(
		product_brand_id, photo_color, is_acoustic, has_hud, has_full_heat_wire
	);

CREATE INDEX product_brand_glass_photos_asset_idx
	ON public.product_brand_glass_photos(media_asset_id)
	WHERE media_asset_id IS NOT NULL;

CREATE INDEX product_brand_glass_photos_active_idx
	ON public.product_brand_glass_photos(is_active, product_brand_id, id);

CREATE FUNCTION public.product_brand_glass_photos_set_updated_at()
RETURNS trigger
LANGUAGE plpgsql
AS $function$
BEGIN
	NEW.updated_at := now();
	RETURN NEW;
END;
$function$;

CREATE TRIGGER product_brand_glass_photos_set_updated_at
BEFORE UPDATE ON public.product_brand_glass_photos
FOR EACH ROW
EXECUTE FUNCTION public.product_brand_glass_photos_set_updated_at();

CREATE VIEW public.product_brand_glass_photos_list AS
SELECT
	photo.id,
	photo.product_brand_id,
	brand.name AS product_brand_name,
	brand.code AS product_brand_code,
	json_build_object('keys', json_build_object('id', brand.id), 'descr', brand.name) AS product_brands_ref,
	photo.photo_color,
	photo.is_acoustic,
	photo.has_hud,
	photo.has_full_heat_wire,
	photo.bsz_manufactured,
	photo.media_asset_id,
	photo.is_active,
	photo.created_at,
	photo.updated_at,
	COALESCE(asset.name, '') AS media_asset_name,
	COALESCE(asset.original_name, '') AS original_name,
	asset.preview_path,
	COALESCE(asset.stored_path, '') AS stored_path,
	COALESCE(asset.content_type, '') AS content_type,
	asset.width,
	asset.height,
	COALESCE(asset.is_active, false) AS media_asset_is_active,
	concat_ws(' ', brand.code, brand.name, photo.photo_color::text, asset.name, asset.original_name) AS search_column
FROM public.product_brand_glass_photos AS photo
JOIN public.product_brands AS brand ON brand.id = photo.product_brand_id
LEFT JOIN public.media_assets AS asset ON asset.id = photo.media_asset_id;

INSERT INTO public.permissions(code, description)
SELECT 'productBrandGlassPhoto.' || action, description
FROM (VALUES
	('create', 'Создание фото бренда производителя стекла'),
	('list', 'Список фото брендов производителей стёкол'),
	('detail', 'Просмотр фото бренда производителя стекла'),
	('update', 'Изменение фото бренда производителя стекла'),
	('delete', 'Удаление фото бренда производителя стекла')
) AS required(action, description)
ON CONFLICT (code) DO UPDATE SET description = EXCLUDED.description;

INSERT INTO public.role_permissions(role_id, permission_code)
SELECT 'admin', code FROM public.permissions
WHERE code LIKE 'productBrandGlassPhoto.%'
ON CONFLICT DO NOTHING;

INSERT INTO public.application_routes(name, path, descr, section, icon, menu_available, is_active)
VALUES
	('productBrandGlassPhotos', '/product-brand-glass-photos', 'Фото брендов производителей ветровых стёкол с опциями', 'Справочники', 'pi pi-images', true, true),
	('productBrandGlassPhotoCreate', '/product-brand-glass-photos/new', 'Создание фото бренда производителя стекла', 'Формы', NULL, false, true),
	('productBrandGlassPhotoEdit', '/product-brand-glass-photos/:id', 'Редактирование фото бренда производителя стекла', 'Формы', NULL, false, true)
ON CONFLICT (name) DO UPDATE
SET path = EXCLUDED.path, descr = EXCLUDED.descr, section = EXCLUDED.section,
	icon = EXCLUDED.icon, menu_available = EXCLUDED.menu_available, is_active = EXCLUDED.is_active;

GRANT SELECT, INSERT, UPDATE, DELETE ON public.product_brand_glass_photos TO steklo;
GRANT USAGE, SELECT ON SEQUENCE public.product_brand_glass_photos_id_seq TO steklo;
GRANT SELECT ON public.product_brand_glass_photos_list TO steklo;

COMMIT;
