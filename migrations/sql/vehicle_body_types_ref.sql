DROP FUNCTION IF EXISTS public.vehicle_body_types_ref(public.catalogue_items);

-- Reference type for public.vehicle_body_types.
CREATE OR REPLACE FUNCTION public.vehicle_body_types_ref(public.vehicle_body_types)
RETURNS json AS
$$
	SELECT json_build_object(
		'keys', json_build_object(
			'id', $1.id
		),
		'descr', $1.name,
		'dataType', 'vehicle_body_types'
	);
$$
LANGUAGE sql VOLATILE COST 100;
