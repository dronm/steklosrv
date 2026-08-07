-- Function: public.vehicle_group_bodies_ref(vehicle_group_bodies)

CREATE OR REPLACE FUNCTION public.vehicle_group_bodies_ref(vehicle_group_bodies)
RETURNS json AS
$$
	SELECT json_build_object(
		'keys', json_build_object(
			'id', $1.id
		),
		'descr', COALESCE(NULLIF($1.descr_cache, ''), $1.name, array_to_string($1.index_codes, ', ')),
		'dataType', 'vehicle_group_bodies'
	);
$$
LANGUAGE sql VOLATILE COST 100;
