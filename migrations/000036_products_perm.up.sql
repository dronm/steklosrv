BEGIN;

INSERT INTO roles (id, name)
VALUES
	('admin', 'Administrator')
ON CONFLICT (id) DO NOTHING;

INSERT INTO permissions (code, description)
VALUES
	('product.create', 'Create product'),
	('product.list', 'List products'),
	('product.detail', 'View product'),
	('product.update', 'Update product'),
	('product.delete', 'Delete product'),

	('productVehicleGroup.create', 'Create product vehicle group'),
	('productVehicleGroup.list', 'List product vehicle groups'),
	('productVehicleGroup.detail', 'View product vehicle group'),
	('productVehicleGroup.update', 'Update product vehicle group'),
	('productVehicleGroup.delete', 'Delete product vehicle group')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_code)
SELECT
	'admin',
	p.code
FROM permissions AS p
WHERE p.code IN (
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
)
ON CONFLICT DO NOTHING;

COMMIT;
