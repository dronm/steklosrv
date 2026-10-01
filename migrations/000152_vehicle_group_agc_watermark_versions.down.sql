BEGIN;

-- Keep the active image on rollback. The removed version links cannot be restored
-- by rerunning this migration; their files remain available in media_assets.
ALTER TABLE public.vehicle_group_agc_carousel_items
	DROP CONSTRAINT vehicle_group_agc_carousel_active_image_ck,
	DROP COLUMN original_media_asset_id,
	DROP COLUMN watermark_removed_media_asset_id,
	DROP COLUMN watermark_revision;

COMMIT;
