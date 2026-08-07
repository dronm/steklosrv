BEGIN;

DELETE FROM role_permissions
WHERE permission_code IN (
	'mainMenu.create',
	'mainMenu.list',
	'mainMenu.detail',
	'mainMenu.update',
	'mainMenu.delete',
	'mainMenu.for_user',

	'productAgc.create',
	'productAgc.update',
	'productAgc.delete',

	'productImage.create',

	'productParserStat.create',
	'productParserStat.update',
	'productParserStat.delete',

	'user.create'
);

DELETE FROM permissions
WHERE code IN (
	'mainMenu.create',
	'mainMenu.list',
	'mainMenu.detail',
	'mainMenu.update',
	'mainMenu.delete',
	'mainMenu.for_user',

	'productAgc.create',
	'productAgc.update',
	'productAgc.delete',

	'productImage.create',

	'productParserStat.create',
	'productParserStat.update',
	'productParserStat.delete',

	'user.create'
);

COMMIT;
