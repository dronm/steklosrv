CREATE OR REPLACE FUNCTION public.vehicle_years_list_text(
	p_year_from int,
	p_year_to int
)
RETURNS text AS
$BODY$
DECLARE
	v_year_to int;
BEGIN
	v_year_to := least(
		coalesce(p_year_to, extract(year from current_date)::int),
		extract(year from current_date)::int
	);

	RETURN (
		SELECT string_agg(year_value::text, ', ' ORDER BY year_value)
		FROM generate_series(p_year_from, v_year_to) AS year_value
	);
END;
$BODY$
LANGUAGE plpgsql
STABLE;
