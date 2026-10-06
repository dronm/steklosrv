BEGIN;

-- Only dependency metadata is removed; persisted image assets remain intact.
ALTER TABLE public.vehicle_group_vehicle_photos DROP COLUMN settings;

COMMIT;
