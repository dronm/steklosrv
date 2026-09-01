BEGIN;

CREATE OR REPLACE VIEW public.media_set_items_list AS
SELECT
	item.media_set_id,
	item.media_asset_id,
	item.sort_order,
	asset.name AS media_asset_name,
	asset.original_name,
	asset.preview_path,
	asset.stored_path,
	asset.content_type,
	asset.width,
	asset.height,
	asset.is_active AS media_asset_is_active
FROM public.media_set_items AS item
JOIN public.media_assets AS asset
	ON asset.id = item.media_asset_id;

INSERT INTO public.permissions(code, description)
VALUES ('mediaSetItem.detail', 'View media set item details')
ON CONFLICT (code) DO UPDATE
SET description = EXCLUDED.description;

INSERT INTO public.role_permissions(role_id, permission_code)
VALUES ('admin', 'mediaSetItem.detail')
ON CONFLICT DO NOTHING;

COMMIT;
