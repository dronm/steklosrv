-- Function: public.vehicle_groups_ref(vehicle_groups)

CREATE OR REPLACE FUNCTION public.vehicle_groups_ref(vehicle_groups)
RETURNS json AS
$$
	SELECT json_build_object(
		'keys', json_build_object(
			'id', $1.id
		),
		'descr', COALESCE(NULLIF($1.name_cache, ''), $1.article_num),
		'dataType', 'vehicle_groups'
	);
$$
LANGUAGE sql VOLATILE COST 100;
