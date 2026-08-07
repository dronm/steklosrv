BEGIN;

INSERT INTO roles (id, name)
VALUES
	('admin', 'Administrator')
ON CONFLICT (id) DO NOTHING;

INSERT INTO permissions (code, description)
VALUES
	('country.create', 'Create country'),
	('country.list', 'List countries'),
	('country.detail', 'View country'),
	('country.update', 'Update country'),
	('country.delete', 'Delete country'),

	('vehicleGroup.create', 'Create vehicle group'),
	('vehicleGroup.list', 'List vehicle groups'),
	('vehicleGroup.detail', 'View vehicle group'),
	('vehicleGroup.update', 'Update vehicle group'),
	('vehicleGroup.delete', 'Delete vehicle group')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_code)
SELECT
	'admin',
	p.code
FROM permissions AS p
WHERE p.code IN (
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
)
ON CONFLICT DO NOTHING;

COMMIT;
