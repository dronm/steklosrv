-- View: users_profile

-- DROP VIEW users_profile;

CREATE OR REPLACE VIEW users_profile AS 
	SELECT
	 	u.id
	 	,u.name
	 	,u.role_id
 	FROM users AS u
	;

