BEGIN;

-- Restore the behavior introduced by migration 000120.
UPDATE public.vehicle_group_glass_summary_columns
SET is_conditionable = true;

COMMIT;
