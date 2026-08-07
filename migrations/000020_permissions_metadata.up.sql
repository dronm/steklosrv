begin;

CREATE TABLE roles (
	id text PRIMARY KEY,
	name text NOT NULL
);

CREATE TABLE permissions (
	code text PRIMARY KEY,
	description text NOT NULL DEFAULT ''
);

CREATE TABLE role_permissions (
	role_id text NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
	permission_code text NOT NULL REFERENCES permissions(code) ON DELETE CASCADE,
	PRIMARY KEY (role_id, permission_code)
);

commit;
