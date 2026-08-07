BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'vehicleRegion.create',
	'vehicleRegion.list',
	'vehicleRegion.detail',
	'vehicleRegion.update',
	'vehicleRegion.delete'
);

DELETE FROM public.permissions
WHERE code IN (
	'vehicleRegion.create',
	'vehicleRegion.list',
	'vehicleRegion.detail',
	'vehicleRegion.update',
	'vehicleRegion.delete'
);

DROP TABLE IF EXISTS public.vehicle_regions;

ALTER TABLE public.vehicle_body_types
	ADD COLUMN name_full text;

-- Restore the legacy representation: code in name, display value in name_full.
UPDATE public.vehicle_body_types
SET
	name_full = name,
	name = code,
	updated_at = now();

ALTER TABLE public.vehicle_body_types
	DROP CONSTRAINT vehicle_body_types_code_check,
	DROP CONSTRAINT vehicle_body_types_code_key,
	DROP COLUMN code;

COMMIT;
