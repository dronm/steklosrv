BEGIN;

-- Photo variants now begin with each binding's current materialized body
-- applicability. Immutable distribution snapshots remain historical records.
CREATE TRIGGER vehicle_group_photo_variants_invalidate
	BEFORE INSERT OR UPDATE OR DELETE ON public.product_vehicle_groups
	FOR EACH STATEMENT EXECUTE FUNCTION public.vehicle_group_photo_variants_invalidate();
CREATE TRIGGER vehicle_group_photo_variants_invalidate
	BEFORE INSERT OR UPDATE OR DELETE ON public.product_vehicle_group_variants
	FOR EACH STATEMENT EXECUTE FUNCTION public.vehicle_group_photo_variants_invalidate();
CREATE TRIGGER vehicle_group_photo_variants_invalidate
	BEFORE INSERT OR UPDATE OR DELETE ON public.product_vehicle_group_bodies
	FOR EACH STATEMENT EXECUTE FUNCTION public.vehicle_group_photo_variants_invalidate();

-- Deleting a distribution header cascades live bindings and their effective
-- scopes. Acquire the source lock before the header row, not during the cascade.
CREATE TRIGGER vehicle_group_photo_variants_invalidate
	BEFORE INSERT OR UPDATE OR DELETE ON public.vehicle_group_product_distributions
	FOR EACH STATEMENT EXECUTE FUNCTION public.vehicle_group_photo_variants_invalidate();

-- Statement triggers also cover parser upserts, kind overrides and product
-- deletion. Normal product edit transactions take this lock before row locks.
CREATE TRIGGER vehicle_group_photo_variants_invalidate
	BEFORE INSERT OR UPDATE OR DELETE ON public.products
	FOR EACH STATEMENT EXECUTE FUNCTION public.vehicle_group_photo_variants_invalidate();
CREATE TRIGGER vehicle_group_photo_variants_invalidate
	BEFORE INSERT OR UPDATE OR DELETE ON public.product_kinds
	FOR EACH STATEMENT EXECUTE FUNCTION public.vehicle_group_photo_variants_invalidate();

-- Force existing cached all-catalogue calculations to be reconciled against
-- live distributions. Variant identities and saved photos are retained.
UPDATE public.vehicle_group_photo_variant_revision SET revision = revision + 1 WHERE singleton;

COMMIT;
