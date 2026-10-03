BEGIN;

DELETE FROM public.vehicle_group_photo_slots
	WHERE slot = 'certificate' OR source_kind = 'framed_photo_bank';
ALTER TABLE public.vehicle_group_photo_slots
	DROP CONSTRAINT vehicle_group_photo_slots_slot_check,
	DROP CONSTRAINT vehicle_group_photo_slots_source_kind_check,
	ADD CONSTRAINT vehicle_group_photo_slots_slot_check CHECK (slot IN ('comparison', 'packaging')),
	ADD CONSTRAINT vehicle_group_photo_slots_source_kind_check CHECK (source_kind = 'photo_bank');

DROP TABLE public.vehicle_group_photo_defaults;
ALTER TABLE public.vehicle_group_photo_settings DROP COLUMN packaging_template_code;

COMMIT;
