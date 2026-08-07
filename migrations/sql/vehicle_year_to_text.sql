CREATE OR REPLACE FUNCTION public.vehicle_year_to_text(p_year_to int)
RETURNS text AS
$BODY$
BEGIN
	RETURN coalesce(p_year_to, extract(year from current_date)::int)::text;
END;
$BODY$
LANGUAGE plpgsql
STABLE;
