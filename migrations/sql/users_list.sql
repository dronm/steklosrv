-- View: users_list

-- DROP VIEW users_list;

CREATE OR REPLACE VIEW users_list AS 
	SELECT
		u.id,
		u.name,
		u.role_id
 	FROM users AS u
	ORDER BY u.name;

