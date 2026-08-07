begin;

DELETE FROM role_permissions WHERE role_id = 'admin';
DELETE FROM permissions WHERE code IN (
	('productParser.create',
	'productParser.list',
	'productParser.detail',
	'productParser.start',
	'productParser.stop',
	'productParser.update',
	'productParser.delete',
	'productAgc.list',
	'productAgc.detail',
	'user.list',
	'user.detail',
	'user.update',
	'user.delete'
);

DELETE FROM roles WHERE id = 'admin';

commit;
