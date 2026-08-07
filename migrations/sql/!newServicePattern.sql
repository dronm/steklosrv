INSERT INTO permissions (code, description)
VALUES
	('mainMenu.create', 'Create main menu item'),
	('mainMenu.list', 'List main menu items'),
	('mainMenu.detail', 'View main menu item'),
	('mainMenu.update', 'Update main menu item'),
	('mainMenu.delete', 'Delete main menu item'),
	('mainMenu.for_user', 'View main menu for current user')
ON CONFLICT (code) DO UPDATE
SET description = EXCLUDED.description;

INSERT INTO role_permissions (role_id, permission_code)
SELECT 'admin', code
FROM permissions
WHERE code IN (
	'mainMenu.create',
	'mainMenu.list',
	'mainMenu.detail',
	'mainMenu.update',
	'mainMenu.delete',
	'mainMenu.for_user'
)
