BEGIN;

DELETE FROM role_permissions
WHERE permission_code IN (
	'product.create',
	'product.list',
	'product.detail',
	'product.update',
	'product.delete',

	'productVehicleGroup.create',
	'productVehicleGroup.list',
	'productVehicleGroup.detail',
	'productVehicleGroup.update',
	'productVehicleGroup.delete'
);

DELETE FROM permissions
WHERE code IN (
	'product.create',
	'product.list',
	'product.detail',
	'product.update',
	'product.delete',

	'productVehicleGroup.create',
	'productVehicleGroup.list',
	'productVehicleGroup.detail',
	'productVehicleGroup.update',
	'productVehicleGroup.delete'
);

COMMIT;
