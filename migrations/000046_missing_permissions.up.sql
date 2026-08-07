BEGIN;

INSERT INTO roles (id, name)
VALUES
	('admin', 'Administrator')
ON CONFLICT (id) DO NOTHING;

WITH required(code, description) AS (
	VALUES
		('mainMenu.create', 'Create main menu item'),
		('mainMenu.list', 'List main menu items'),
		('mainMenu.detail', 'View main menu item'),
		('mainMenu.update', 'Update main menu item'),
		('mainMenu.delete', 'Delete main menu item'),
		('mainMenu.for_user', 'View current user main menu'),

		('productAgc.create', 'Create AGC product'),
		('productAgc.update', 'Update AGC product'),
		('productAgc.delete', 'Delete AGC product'),

		('productImage.create', 'Create product image'),

		('productParserStat.create', 'Create product parser stat'),
		('productParserStat.update', 'Update product parser stat'),
		('productParserStat.delete', 'Delete product parser stat'),

		('user.create', 'Create user')
)
INSERT INTO permissions (code, description)
SELECT
	required.code,
	required.description
FROM required
ON CONFLICT (code) DO NOTHING;

WITH required(permission_code) AS (
	VALUES
		('mainMenu.create'),
		('mainMenu.list'),
		('mainMenu.detail'),
		('mainMenu.update'),
		('mainMenu.delete'),
		('mainMenu.for_user'),

		('productAgc.create'),
		('productAgc.update'),
		('productAgc.delete'),

		('productImage.create'),

		('productParserStat.create'),
		('productParserStat.update'),
		('productParserStat.delete'),

		('user.create')
)
INSERT INTO role_permissions (role_id, permission_code)
SELECT
	'admin',
	required.permission_code
FROM required
ON CONFLICT DO NOTHING;

COMMIT;
