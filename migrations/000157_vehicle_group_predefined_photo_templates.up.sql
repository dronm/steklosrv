BEGIN;

ALTER TABLE public.vehicle_group_common_photos
	ADD COLUMN logo boolean NOT NULL DEFAULT false;

-- Existing selected decorations become enabled logo checkboxes. Keep the old
-- template codes as rendering provenance and for rollback to the old GUI.
UPDATE public.vehicle_group_subgroup_photos
SET logo = template_code IS NOT NULL
WHERE slot IN ('catalog', 'customer');
UPDATE public.vehicle_group_common_photos
SET logo = template_code IS NOT NULL;

INSERT INTO public.vehicle_group_photo_settings(vehicle_group_id, logo)
SELECT group_row.id, true
FROM public.vehicle_groups AS group_row
LEFT JOIN public.vehicle_group_photo_settings AS settings ON settings.vehicle_group_id = group_row.id
LEFT JOIN public.vehicle_group_photo_defaults AS defaults ON defaults.id
WHERE COALESCE(settings.packaging_template_code, defaults.packaging_template_code) IS NOT NULL
ON CONFLICT (vehicle_group_id) DO UPDATE SET logo = true;

COMMIT;
