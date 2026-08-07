BEGIN;

INSERT INTO roles (id, name)
VALUES
	('admin', 'Administrator')
ON CONFLICT (id) DO NOTHING;

INSERT INTO permissions (code, description)
VALUES
	('progAbout.info', 'View program information')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_code)
VALUES
	('admin', 'progAbout.info')
ON CONFLICT DO NOTHING;

COMMIT;
