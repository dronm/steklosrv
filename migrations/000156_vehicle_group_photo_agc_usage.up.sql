BEGIN;

ALTER TABLE public.vehicle_group_subgroup_photos
	ADD COLUMN source_item_id bigint REFERENCES public.vehicle_group_agc_carousel_items(id) ON DELETE SET NULL;
ALTER TABLE public.vehicle_group_common_photos
	ADD COLUMN source_item_id bigint REFERENCES public.vehicle_group_agc_carousel_items(id) ON DELETE SET NULL;

CREATE INDEX vehicle_group_subgroup_photos_source_idx
	ON public.vehicle_group_subgroup_photos(source_item_id) WHERE source_item_id IS NOT NULL;
CREATE INDEX vehicle_group_common_photos_source_idx
	ON public.vehicle_group_common_photos(source_item_id) WHERE source_item_id IS NOT NULL;

-- Recover earlier rendered photos only where explicit provenance identifies
-- an existing AGC item in the same vehicle group. Text comparison tolerates
-- malformed historic metadata without casting it to bigint.
UPDATE public.vehicle_group_subgroup_photos AS photo
SET source_item_id = item.id
FROM public.vehicle_group_variants AS variant,
	public.media_assets AS asset,
	public.vehicle_group_agc_carousel_items AS item,
	public.vehicle_group_agc_carousels AS carousel
WHERE variant.id = photo.vehicle_group_variant_id
	AND asset.id = photo.media_asset_id
	AND asset.metadata->>'source_item_id' = item.id::text
	AND carousel.id = item.carousel_id
	AND carousel.vehicle_group_id = variant.vehicle_group_id;

UPDATE public.vehicle_group_common_photos AS photo
SET source_item_id = item.id
FROM public.media_assets AS asset,
	public.vehicle_group_agc_carousel_items AS item,
	public.vehicle_group_agc_carousels AS carousel
WHERE asset.id = photo.media_asset_id
	AND asset.metadata->>'source_item_id' = item.id::text
	AND carousel.id = item.carousel_id
	AND carousel.vehicle_group_id = photo.vehicle_group_id;

COMMIT;
