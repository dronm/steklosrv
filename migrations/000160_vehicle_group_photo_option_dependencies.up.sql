BEGIN;

-- Existing processed photos keep their output. GET reports missing dependency
-- snapshots as needing review until the user explicitly processes them again.
ALTER TABLE public.vehicle_group_vehicle_photos
	ADD COLUMN settings jsonb NOT NULL DEFAULT '{}'::jsonb
		CHECK (jsonb_typeof(settings) = 'object');

COMMIT;
