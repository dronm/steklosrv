BEGIN;

INSERT INTO roles (id, name)
VALUES
	('admin', 'Administrator')
ON CONFLICT (id) DO NOTHING;

INSERT INTO permissions (code, description)
VALUES
	('productParser.create', 'Create product parser'),
	('productParser.list', 'List product parsers'),
	('productParser.detail', 'View product parser'),
	('productParser.start', 'Start product parser'),
	('productParser.status', 'Status of the product parser'),
	('productParser.stop', 'Stop product parser'),
	('productParser.update', 'Update product parser'),
	('productParser.delete', 'Delete product parser'),

	('productParserStat.list', 'List product parsers'),
	('productParserStat.detail', 'View product parser'),

	('productAgc.list', 'List AGC products'),
	('productAgc.detail', 'View AGC product'),
	('user.list', 'List users'),
	('user.detail', 'View user'),
	('user.update', 'Update user'),
	('user.delete', 'Delete user'),
	('user.logout', 'Logout user')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_code)
SELECT 'admin', code
FROM permissions
ON CONFLICT DO NOTHING;

COMMIT;
