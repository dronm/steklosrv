BEGIN;

DROP VIEW IF EXISTS public.vehicle_group_variant_effective_bodies;
DROP FUNCTION IF EXISTS public.vehicle_merge_group_variants(text, text);
DROP TABLE IF EXISTS public.vehicle_group_variant_twins;

COMMIT;
