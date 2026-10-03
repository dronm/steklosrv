BEGIN;
ALTER TABLE public.vehicle_group_common_photos DROP COLUMN source_item_id;
ALTER TABLE public.vehicle_group_subgroup_photos DROP COLUMN source_item_id;
COMMIT;
