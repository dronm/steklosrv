BEGIN;

CREATE TABLE IF NOT EXISTS public.vehicle_body_names
(
	id serial,
	name text COLLATE pg_catalog."default" NOT NULL,
	CONSTRAINT vehicle_body_names_pkey PRIMARY KEY (id)
);

CREATE UNIQUE INDEX IF NOT EXISTS vehicle_body_names_name_uidx
	ON public.vehicle_body_names USING btree
	(lower(name) COLLATE pg_catalog."default" ASC NULLS LAST);

INSERT INTO roles (id, name)
VALUES
	('admin', 'Administrator')
ON CONFLICT (id) DO NOTHING;

INSERT INTO permissions (code, description)
VALUES
	('vehicleBodyName.create', 'Create vehicle body name'),
	('vehicleBodyName.list', 'List vehicle body names'),
	('vehicleBodyName.detail', 'View vehicle body name'),
	('vehicleBodyName.update', 'Update vehicle body name'),
	('vehicleBodyName.delete', 'Delete vehicle body name')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_code)
SELECT
	'admin',
	p.code
FROM permissions AS p
WHERE p.code IN (
	'vehicleBodyName.create',
	'vehicleBodyName.list',
	'vehicleBodyName.detail',
	'vehicleBodyName.update',
	'vehicleBodyName.delete'
)
ON CONFLICT DO NOTHING;

COMMIT;
