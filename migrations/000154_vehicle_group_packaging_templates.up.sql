BEGIN;

ALTER TABLE public.vehicle_group_photo_settings
	ADD COLUMN packaging_template_code text
		REFERENCES public.media_bank_entries(code) ON UPDATE CASCADE ON DELETE SET NULL;

CREATE TABLE public.vehicle_group_photo_defaults (
	id boolean PRIMARY KEY DEFAULT true CHECK (id),
	packaging_template_code text
		REFERENCES public.media_bank_entries(code) ON UPDATE CASCADE ON DELETE SET NULL
);
INSERT INTO public.vehicle_group_photo_defaults(id) VALUES (true);

ALTER TABLE public.vehicle_group_photo_slots
	DROP CONSTRAINT vehicle_group_photo_slots_slot_check,
	DROP CONSTRAINT vehicle_group_photo_slots_source_kind_check,
	ADD CONSTRAINT vehicle_group_photo_slots_slot_check
		CHECK (slot IN ('comparison', 'packaging', 'certificate')),
	ADD CONSTRAINT vehicle_group_photo_slots_source_kind_check CHECK (
		(slot = 'comparison' AND source_kind = 'photo_bank') OR
		(slot = 'packaging' AND source_kind IN ('photo_bank', 'framed_photo_bank')) OR
		(slot = 'certificate' AND source_kind = 'fallback')
	);

GRANT SELECT, INSERT, UPDATE, DELETE ON public.vehicle_group_photo_defaults TO steklo;

COMMIT;
