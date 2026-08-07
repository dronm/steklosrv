BEGIN;

DROP TABLE IF EXISTS public.vehicle_groups CASCADE;
DROP FUNCTION IF EXISTS int_to_roman(int);
DROP TYPE IF EXISTS vehicle_generation_descr_type;

COMMIT;
