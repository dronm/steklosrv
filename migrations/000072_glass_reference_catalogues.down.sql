BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'supplier.create',
	'supplier.list',
	'supplier.detail',
	'supplier.update',
	'supplier.delete',
	'country.create',
	'country.list',
	'country.detail',
	'country.update',
	'country.delete',
	'glassManufacturingType.create',
	'glassManufacturingType.list',
	'glassManufacturingType.detail',
	'glassManufacturingType.update',
	'glassManufacturingType.delete',
	'glassMountType.create',
	'glassMountType.list',
	'glassMountType.detail',
	'glassMountType.update',
	'glassMountType.delete',
	'vehicleSteeringPosition.create',
	'vehicleSteeringPosition.list',
	'vehicleSteeringPosition.detail',
	'vehicleSteeringPosition.update',
	'vehicleSteeringPosition.delete',
	'sunStripColor.create',
	'sunStripColor.list',
	'sunStripColor.detail',
	'sunStripColor.update',
	'sunStripColor.delete'
);

DELETE FROM public.permissions
WHERE code IN (
	'supplier.create',
	'supplier.list',
	'supplier.detail',
	'supplier.update',
	'supplier.delete',
	'country.create',
	'country.list',
	'country.detail',
	'country.update',
	'country.delete',
	'glassManufacturingType.create',
	'glassManufacturingType.list',
	'glassManufacturingType.detail',
	'glassManufacturingType.update',
	'glassManufacturingType.delete',
	'glassMountType.create',
	'glassMountType.list',
	'glassMountType.detail',
	'glassMountType.update',
	'glassMountType.delete',
	'vehicleSteeringPosition.create',
	'vehicleSteeringPosition.list',
	'vehicleSteeringPosition.detail',
	'vehicleSteeringPosition.update',
	'vehicleSteeringPosition.delete',
	'sunStripColor.create',
	'sunStripColor.list',
	'sunStripColor.detail',
	'sunStripColor.update',
	'sunStripColor.delete'
);

DROP TABLE IF EXISTS public.sun_strip_colors;
DROP TABLE IF EXISTS public.vehicle_steering_positions;
DROP TABLE IF EXISTS public.glass_mount_types;
DROP TABLE IF EXISTS public.glass_manufacturing_types;
DROP TABLE IF EXISTS public.suppliers;

COMMIT;
