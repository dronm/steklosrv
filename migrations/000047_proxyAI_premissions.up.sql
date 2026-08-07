BEGIN;

WITH required(code, description) AS (
	VALUES

		('proxyAI.balance', 'Get proxyAI balance')
)
INSERT INTO permissions (code, description)
SELECT
	required.code,
	required.description
FROM required
ON CONFLICT (code) DO NOTHING;

WITH required(permission_code) AS (
	VALUES
		('proxyAI.balance')
)
INSERT INTO role_permissions (role_id, permission_code)
SELECT
	'admin',
	required.permission_code
FROM required
ON CONFLICT DO NOTHING;

COMMIT;

