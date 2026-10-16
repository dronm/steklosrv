BEGIN;

UPDATE public.vehicle_group_vehicle_photos
SET texts = jsonb_build_array('', texts -> 0, texts -> 1, texts -> 2, ''),
	settings = settings - 'catalog_captions_rendered'
WHERE slot = 'catalog';

-- Unsupported slot bindings cannot be kept under the preceding schema.
-- Their media assets and all remaining photo bindings are retained.
DELETE FROM public.vehicle_group_common_photos
WHERE slot IN ('equipment_9', 'equipment_10');
ALTER TABLE public.vehicle_group_common_photos
	DROP CONSTRAINT IF EXISTS vehicle_group_common_photos_slot_check;
ALTER TABLE public.vehicle_group_common_photos
	ADD CONSTRAINT vehicle_group_common_photos_slot_check CHECK (slot IN (
		'options_external', 'glass_inside', 'options_inside',
		'equipment_collage_1', 'equipment_collage_2', 'brand_properties',
		'equipment_1', 'equipment_2', 'equipment_3', 'equipment_4',
		'equipment_5', 'equipment_6', 'equipment_7', 'equipment_8'
	));
ALTER TABLE public.product_kinds DROP COLUMN photo_caption;

COMMIT;
