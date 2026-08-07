BEGIN;

DELETE FROM role_permissions
WHERE permission_code = 'progAbout.info';

DELETE FROM permissions
WHERE code = 'progAbout.info';

COMMIT;
