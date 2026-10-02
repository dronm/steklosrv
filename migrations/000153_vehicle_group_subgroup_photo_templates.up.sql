BEGIN;

ALTER TABLE public.vehicle_group_subgroup_photos
	ADD COLUMN template_code text REFERENCES public.media_bank_entries(code) ON DELETE RESTRICT;

CREATE INDEX vehicle_group_subgroup_photos_template_idx
	ON public.vehicle_group_subgroup_photos(template_code);

-- Keep the deprecated logo column so rollback preserves its previous values.
-- New subgroup photo handlers only read and write template_code.

COMMIT;
