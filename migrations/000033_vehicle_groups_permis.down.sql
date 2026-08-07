BEGIN;

DELETE FROM role_permissions
WHERE permission_code IN (
	'country.create',
	'country.list',
	'country.detail',
	'country.update',
	'country.delete',

	'vehicleGroup.create',
	'vehicleGroup.list',
	'vehicleGroup.detail',
	'vehicleGroup.update',
	'vehicleGroup.delete'
);

DELETE FROM permissions
WHERE code IN (
	'country.create',
	'country.list',
	'country.detail',
	'country.update',
	'country.delete',

	'vehicleGroup.create',
	'vehicleGroup.list',
	'vehicleGroup.detail',
	'vehicleGroup.update',
	'vehicleGroup.delete'
);

COMMIT;
