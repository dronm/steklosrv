BEGIN;

DELETE FROM role_permissions
WHERE permission_code IN (
	'productImage.list',
	'productImage.upload',
	'productImage.uploadUrl',
	'productImage.delete',
	'productImage.order',
	'productImage.removeWatermarks'
);

DELETE FROM permissions
WHERE code IN (
	'productImage.list',
	'productImage.upload',
	'productImage.uploadUrl',
	'productImage.delete',
	'productImage.order',
	'productImage.removeWatermarks'
);

COMMIT;
