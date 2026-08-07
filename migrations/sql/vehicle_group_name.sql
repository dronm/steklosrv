CREATE OR REPLACE FUNCTION public.vehicle_group_name(
	p_brand jsonb,
	p_model jsonb,
	p_generation jsonb,
	p_region jsonb DEFAULT NULL,
	p_body jsonb DEFAULT NULL
)
RETURNS jsonb AS
$BODY$
DECLARE
	v_year_from int;
	v_year_to int;
	v_year_to_text text;
	v_years_list text;
	v_region_name text;
	v_region_descr text;
	v_generation_code text;
	v_generation_num text;
	v_generation_num_rome text;
	v_restyling_name text;
	v_body_text text;
	v_group text;
	v_selection text;
BEGIN
	v_year_from := nullif(p_generation ->> 'year_from', '')::int;
	v_year_to := nullif(p_generation ->> 'year_to', '')::int;
	v_year_to_text := public.vehicle_year_to_text(v_year_to);
	v_years_list := public.vehicle_years_list_text(v_year_from, v_year_to);

	v_region_name := nullif(p_region ->> 'name', '');
	v_region_descr := nullif(p_region ->> 'descr', '');

	v_generation_code := nullif(p_generation ->> 'code', '');
	v_generation_num := nullif(p_generation ->> 'num', '');
	v_generation_num_rome := nullif(p_generation ->> 'num_rome', '');
	v_restyling_name := nullif(p_generation #>> '{restyling,name}', '');

	v_body_text := public.vehicle_body_text(p_body);

	v_group := public.vehicle_compact_text(
		concat_ws(
			' ',
			nullif(p_brand ->> 'name_lat', ''),
			nullif(p_model ->> 'name_lat', ''),
			CASE
				WHEN v_region_name IS NULL THEN NULL
				ELSE '(' || v_region_name || ' Market)'
			END,
			CASE
				WHEN v_generation_code IS NULL THEN NULL
				ELSE '(' || v_generation_code || ')'
			END,
			v_generation_num_rome,
			v_restyling_name,
			'(' || v_year_from::text || '-' || v_year_to_text || ' г.)',
			nullif(v_body_text, '')
		)
	);

	v_selection := public.vehicle_compact_text(
		concat_ws(
			' ',
			nullif(p_brand ->> 'name_lat', ''),
			nullif(p_model ->> 'name_lat', ''),
			'/',
			nullif(p_brand ->> 'name_rus', ''),
			nullif(p_model ->> 'name_rus', ''),
			v_region_descr,
			v_generation_num || ' поколение',
			v_restyling_name,
			'(' || v_years_list || ' годы выпуска)',
			CASE
				WHEN v_body_text = '' THEN NULL
				ELSE 'в кузове ' || v_body_text
			END
		)
	);

	RETURN jsonb_build_object(
		'group', v_group,
		'selection', v_selection
	);
END;
$BODY$
LANGUAGE plpgsql
STABLE;
