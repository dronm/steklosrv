BEGIN;

-- Reconcile cached scopes against the restored application's source selection.
-- Existing variant identities and photos remain available in their archives.
UPDATE public.vehicle_group_photo_variant_revision SET revision = revision + 1 WHERE singleton;

COMMIT;
