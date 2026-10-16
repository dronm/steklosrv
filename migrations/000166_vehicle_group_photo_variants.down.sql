BEGIN;

DROP TRIGGER vehicle_group_photo_variants_invalidate ON public.vehicle_group_bodies;
DROP TRIGGER vehicle_group_photo_variants_invalidate ON public.vehicle_group_variants;
DROP TRIGGER vehicle_group_photo_variants_invalidate ON public.vehicle_group_variant_twins;
DROP TRIGGER vehicle_group_photo_variants_invalidate ON public.vehicle_groups;
DROP TRIGGER vehicle_group_photo_variants_invalidate ON public.vehicle_models;
DROP TRIGGER vehicle_group_photo_variants_invalidate ON public.vehicle_brands;
DROP TRIGGER vehicle_group_photo_variants_invalidate ON public.vehicle_body_types;
DROP FUNCTION public.vehicle_group_photo_variants_invalidate();

-- Derived variants can combine several source bodies, so downgrade cannot
-- faithfully restore individual body associations. Editable bindings reset.
DELETE FROM public.vehicle_group_vehicle_photos;
DELETE FROM public.vehicle_group_common_photos;
ALTER TABLE public.vehicle_group_vehicle_photos
	DROP CONSTRAINT vehicle_group_vehicle_photos_pkey,
	DROP COLUMN photo_variant_id,
	ADD COLUMN vehicle_group_body_id integer NOT NULL REFERENCES public.vehicle_group_bodies(id) ON DELETE CASCADE,
	ADD PRIMARY KEY (vehicle_group_id,vehicle_group_body_id,slot);
ALTER TABLE public.vehicle_group_common_photos
	DROP CONSTRAINT vehicle_group_common_photos_pkey,
	DROP COLUMN glass_kind,
	ADD PRIMARY KEY (vehicle_group_id,slot);
ALTER TABLE public.vehicle_group_photo_settings DROP COLUMN selected_glass_kind;
DROP TABLE public.vehicle_group_photo_variant_sync;
DROP TABLE public.vehicle_group_photo_variant_revision;
DROP TABLE public.vehicle_group_photo_variants;

COMMIT;
