CREATE OR REPLACE FUNCTION public.vehicle_compact_text(p_value text)
RETURNS text AS
$BODY$
BEGIN
	RETURN trim(regexp_replace(coalesce(p_value, ''), '\s+', ' ', 'g'));
END;
$BODY$
LANGUAGE plpgsql
IMMUTABLE;
