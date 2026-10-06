BEGIN;
ALTER TABLE public.vehicle_group_common_photos DROP CONSTRAINT vehicle_group_common_photos_slot_check;
ALTER TABLE public.vehicle_group_common_photos ADD CONSTRAINT vehicle_group_common_photos_slot_check CHECK (slot IN ('options_external','glass_inside','options_inside','equipment_collage_1','equipment_collage_2','brand_properties','equipment_1','equipment_2','equipment_3','equipment_4','equipment_5','equipment_6','equipment_7','equipment_8'));
ALTER TABLE public.vehicle_group_common_photos
	ADD COLUMN source_item_ids jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(source_item_ids) = 'array'),
	ADD COLUMN settings jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(settings) = 'object');
COMMIT;
