BEGIN;

DELETE FROM public.role_permissions WHERE permission_code LIKE 'productBrandGlassPhoto.%';
DELETE FROM public.permissions WHERE code LIKE 'productBrandGlassPhoto.%';

-- Preserve administrator-created menu items during rollback, but hide their routes.
UPDATE public.application_routes SET is_active = false
WHERE name IN ('productBrandGlassPhotos', 'productBrandGlassPhotoCreate', 'productBrandGlassPhotoEdit');
DELETE FROM public.application_routes AS route
WHERE route.name IN ('productBrandGlassPhotos', 'productBrandGlassPhotoCreate', 'productBrandGlassPhotoEdit')
	AND NOT EXISTS (SELECT 1 FROM public.main_menus AS menu WHERE menu.route_id = route.id);

DROP VIEW public.product_brand_glass_photos_list;
DROP TABLE public.product_brand_glass_photos;
DROP FUNCTION public.product_brand_glass_photos_set_updated_at();
DROP TYPE public.photo_color;

COMMIT;
