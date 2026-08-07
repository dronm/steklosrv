-- View: public.users_detail

 --DROP VIEW public.users_detail;

CREATE OR REPLACE VIEW public.users_detail AS 
	SELECT
		u.id,
		u.name,
		u.role_id,
		u.locale_id
		
	FROM users AS u
	;



