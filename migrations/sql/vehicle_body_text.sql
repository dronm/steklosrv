CREATE OR REPLACE FUNCTION public.vehicle_body_text(p_body jsonb)
RETURNS text AS
$BODY$
BEGIN
	IF p_body IS NULL OR p_body = 'null'::jsonb THEN
		RETURN '';
	END IF;

	RETURN public.vehicle_compact_text(
		concat_ws(
			' ',
			nullif(p_body ->> 'code', ''),
			nullif(p_body ->> 'name', ''),
			nullif(p_body #>> '{body_type,name}', '')
		)
	);
END;
$BODY$
LANGUAGE plpgsql
IMMUTABLE;
