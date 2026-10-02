BEGIN;

DROP INDEX public.vehicle_group_subgroup_photos_template_idx;
ALTER TABLE public.vehicle_group_subgroup_photos DROP COLUMN template_code;

COMMIT;
