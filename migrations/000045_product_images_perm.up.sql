BEGIN;

INSERT INTO roles (id, name)
VALUES
	('admin', 'Administrator')
ON CONFLICT (id) DO NOTHING;

INSERT INTO permissions (code, description)
VALUES
	('productImage.list', 'List product images'),
	('productImage.upload', 'Upload product image'),
	('productImage.uploadUrl', 'Upload product image from URL'),
	('productImage.delete', 'Delete product image'),
	('productImage.order', 'Change product image order'),
	('productImage.removeWatermarks', 'Remove image watermarks')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_code)
SELECT
	'admin',
	p.code
FROM permissions AS p
WHERE p.code IN (
	'productImage.list',
	'productImage.upload',
	'productImage.uploadUrl',
	'productImage.delete',
	'productImage.order',
	'productImage.removeWatermarks'
)
ON CONFLICT DO NOTHING;

COMMIT;
