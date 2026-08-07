
BEGIN;

WITH required(permission_code) AS (
	VALUES
		('vehicle.create'),
		('vehicle.list'),
		('vehicle.detail'),
		('vehicle.update'),
		('vehicle.delete'),

		('vehicleGroupVehicle.create'),
		('vehicleGroupVehicle.list'),
		('vehicleGroupVehicle.detail'),
		('vehicleGroupVehicle.update'),
		('vehicleGroupVehicle.delete')

)
INSERT INTO permissions (
	code
)
SELECT
	required.permission_code
FROM required
ON CONFLICT DO NOTHING;

-- role bindings
WITH required(permission_code) AS (
	VALUES
		('vehicle.create'),
		('vehicle.list'),
		('vehicle.detail'),
		('vehicle.update'),
		('vehicle.delete'),

		('vehicleGroupVehicle.create'),
		('vehicleGroupVehicle.list'),
		('vehicleGroupVehicle.detail'),
		('vehicleGroupVehicle.update'),
		('vehicleGroupVehicle.delete')
)
INSERT INTO role_permissions (
	role_id,
	permission_code
)
SELECT
	'admin',
	required.permission_code
FROM required
ON CONFLICT DO NOTHING;

COMMIT;

