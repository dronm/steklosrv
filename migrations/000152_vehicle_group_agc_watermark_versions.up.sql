BEGIN;

ALTER TABLE public.vehicle_group_agc_carousel_items
	ADD COLUMN original_media_asset_id text REFERENCES public.media_assets(id) ON DELETE RESTRICT,
	ADD COLUMN watermark_removed_media_asset_id text REFERENCES public.media_assets(id) ON DELETE RESTRICT,
	ADD COLUMN watermark_revision bigint NOT NULL DEFAULT 0 CHECK (watermark_revision >= 0);

UPDATE public.vehicle_group_agc_carousel_items SET original_media_asset_id = media_asset_id;

ALTER TABLE public.vehicle_group_agc_carousel_items
	ALTER COLUMN original_media_asset_id SET NOT NULL,
	ADD CONSTRAINT vehicle_group_agc_carousel_active_image_ck CHECK (
		media_asset_id = original_media_asset_id OR (
			watermark_removed_media_asset_id IS NOT NULL AND media_asset_id = watermark_removed_media_asset_id
		)
	);

CREATE INDEX vehicle_group_agc_carousel_original_asset_idx
	ON public.vehicle_group_agc_carousel_items(original_media_asset_id);
CREATE INDEX vehicle_group_agc_carousel_watermark_asset_idx
	ON public.vehicle_group_agc_carousel_items(watermark_removed_media_asset_id)
	WHERE watermark_removed_media_asset_id IS NOT NULL;

COMMIT;
