CREATE OR REPLACE FUNCTION public.vehicle_body_text(p_body jsonb)
RETURNS text AS
$BODY$
DECLARE
	v_body_type_name text;
BEGIN
	IF p_body IS NULL OR p_body = 'null'::jsonb THEN
		RETURN '';
	END IF;

	-- The ID is authoritative. Ignore a cached body_type.name after catalogue edits.
	SELECT bt.name INTO v_body_type_name
	FROM public.vehicle_body_types AS bt
	WHERE bt.id::text = p_body #>> '{body_type,id}';

	RETURN public.vehicle_compact_text(
		concat_ws(
			' ',
			nullif(p_body ->> 'code', ''),
			nullif(p_body ->> 'name', ''),
			v_body_type_name
		)
	);
END;
$BODY$
LANGUAGE plpgsql
STABLE;
