BEGIN;

DROP VIEW IF EXISTS vehicle_groups_list;

ALTER TABLE vehicle_groups DROP COLUMN IF EXISTS generation_num_descr_type;

DROP TYPE vehicle_generation_num_descr_type;

COMMIT;
