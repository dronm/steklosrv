BEGIN;
DELETE FROM public.vehicle_group_common_photos WHERE slot NOT IN ('options_external', 'glass_inside', 'options_inside');
ALTER TABLE public.vehicle_group_common_photos DROP CONSTRAINT vehicle_group_common_photos_slot_check;
ALTER TABLE public.vehicle_group_common_photos ADD CONSTRAINT vehicle_group_common_photos_slot_check CHECK (slot IN ('options_external', 'glass_inside', 'options_inside'));
ALTER TABLE public.vehicle_group_common_photos DROP COLUMN source_item_ids, DROP COLUMN settings;
COMMIT;
