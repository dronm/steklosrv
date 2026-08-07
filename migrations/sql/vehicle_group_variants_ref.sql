-- Function: public.vehicle_group_variants_ref(vehicle_group_variants)

CREATE OR REPLACE FUNCTION public.vehicle_group_variants_ref(vehicle_group_variants)
RETURNS json AS
$$
	SELECT json_build_object(
		'keys', json_build_object(
			'id', $1.id
		),
		'descr', COALESCE(NULLIF($1.name_cache, ''), $1.article_num),
		'dataType', 'vehicle_group_variants'
	);
$$
LANGUAGE sql VOLATILE COST 100;
