-- View: public.users_login

 --DROP VIEW public.users_login;

CREATE OR REPLACE VIEW public.users_login AS 
	SELECT
		u.id,
		u.name,
		u.role_id,
		create_dt,
		banned,
		locale_id,
		(SELECT string_agg(bn.hash,',') FROM login_device_bans bn WHERE bn.user_id=u.id) AS ban_hash,
		u.pwd
		
	FROM users AS u
	;


