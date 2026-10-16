BEGIN;

-- Catalogue names remain plural labels; photo captions use the editable
-- singular wording printed on a vehicle's main photo.
ALTER TABLE public.product_kinds
	ADD COLUMN photo_caption text NOT NULL DEFAULT '';

UPDATE public.product_kinds
SET photo_caption = CASE code
	WHEN 'windshield' THEN 'лобовое стекло'
	WHEN 'rear_glass' THEN 'заднее стекло'
	WHEN 'side_glass' THEN 'боковое стекло'
	WHEN 'other' THEN 'автомобильное стекло'
	ELSE ''
END
WHERE code IN ('windshield', 'rear_glass', 'side_glass', 'other');

-- The previous catalogue editor submitted hidden main-photo defaults:
-- glass caption, vehicle, years, Russian name, options. Keep saved photos,
-- and move their three editable vehicle values into the catalogue order.
UPDATE public.vehicle_group_vehicle_photos
SET texts = jsonb_build_array(texts -> 1, texts -> 2, texts -> 3, '', ''),
	settings = jsonb_set(settings, '{catalog_captions_rendered}', 'false'::jsonb)
WHERE slot = 'catalog';

ALTER TABLE public.vehicle_group_common_photos
	DROP CONSTRAINT IF EXISTS vehicle_group_common_photos_slot_check;
ALTER TABLE public.vehicle_group_common_photos
	ADD CONSTRAINT vehicle_group_common_photos_slot_check CHECK (slot IN (
		'options_external', 'glass_inside', 'options_inside',
		'equipment_collage_1', 'equipment_collage_2', 'brand_properties',
		'equipment_1', 'equipment_2', 'equipment_3', 'equipment_4', 'equipment_5',
		'equipment_6', 'equipment_7', 'equipment_8', 'equipment_9', 'equipment_10'
	));

COMMIT;
