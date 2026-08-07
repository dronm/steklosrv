BEGIN;

INSERT INTO roles (id, name)
VALUES
	('admin', 'Administrator')
ON CONFLICT (id) DO NOTHING;

WITH required(code, description) AS (
	VALUES
		('vehicleGroupVariant.create', 'Create vehicle group variant'),
		('vehicleGroupVariant.list', 'List vehicle group variants'),
		('vehicleGroupVariant.detail', 'View vehicle group variant'),
		('vehicleGroupVariant.update', 'Update vehicle group variant'),
		('vehicleGroupVariant.delete', 'Delete vehicle group variant'),
		('vehicleGroupVariant.merge', 'Merge vehicle group variants'),

		('vehicleGroupBody.create', 'Create vehicle group body'),
		('vehicleGroupBody.list', 'List vehicle group bodies'),
		('vehicleGroupBody.detail', 'View vehicle group body'),
		('vehicleGroupBody.update', 'Update vehicle group body'),
		('vehicleGroupBody.delete', 'Delete vehicle group body'),

		('vehicleGroupVariantTwin.create', 'Create vehicle group variant twin'),
		('vehicleGroupVariantTwin.list', 'List vehicle group variant twins'),
		('vehicleGroupVariantTwin.detail', 'View vehicle group variant twin'),
		('vehicleGroupVariantTwin.update', 'Update vehicle group variant twin'),
		('vehicleGroupVariantTwin.delete', 'Delete vehicle group variant twin')
)
INSERT INTO permissions (code, description)
SELECT
	required.code,
	required.description
FROM required
ON CONFLICT (code) DO NOTHING;

WITH required(permission_code) AS (
	VALUES
		('vehicleGroupVariant.create'),
		('vehicleGroupVariant.list'),
		('vehicleGroupVariant.detail'),
		('vehicleGroupVariant.update'),
		('vehicleGroupVariant.delete'),
		('vehicleGroupVariant.merge'),

		('vehicleGroupBody.create'),
		('vehicleGroupBody.list'),
		('vehicleGroupBody.detail'),
		('vehicleGroupBody.update'),
		('vehicleGroupBody.delete'),

		('vehicleGroupVariantTwin.create'),
		('vehicleGroupVariantTwin.list'),
		('vehicleGroupVariantTwin.detail'),
		('vehicleGroupVariantTwin.update'),
		('vehicleGroupVariantTwin.delete')
)
INSERT INTO role_permissions (role_id, permission_code)
SELECT
	'admin',
	required.permission_code
FROM required
ON CONFLICT DO NOTHING;

COMMIT;
