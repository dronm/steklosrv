BEGIN;

DELETE FROM role_permissions
WHERE permission_code IN (
	'vehicleBodyName.create',
	'vehicleBodyName.list',
	'vehicleBodyName.detail',
	'vehicleBodyName.update',
	'vehicleBodyName.delete'
);

DELETE FROM permissions
WHERE code IN (
	'vehicleBodyName.create',
	'vehicleBodyName.list',
	'vehicleBodyName.detail',
	'vehicleBodyName.update',
	'vehicleBodyName.delete'
);

DROP TABLE IF EXISTS public.vehicle_body_names;

COMMIT;
