BEGIN;

-- Reconcile existing scopes with subgroup-only applicability. Stable variant
-- identities, archived variants, saved photos and manual settings are retained.
-- A subgroup without covered bodies contributes its own production years.
UPDATE public.vehicle_group_photo_variant_revision SET revision = revision + 1 WHERE singleton;

COMMIT;
