--Refrerece type
--DROP FUNCTION vehicle_brands_ref(vehicle_brands);

CREATE OR REPLACE FUNCTION vehicle_brands_ref(vehicle_brands)
  RETURNS json AS
$$
	SELECT json_build_object(
		'keys',json_build_object(
			'id',$1.id    
		),	
		'descr', CASE WHEN $1.default_name = 'rus'::vehicle_default_name THEN COALESCE(NULLIF($1.name_rus, ''), $1.name) ELSE $1.name END,
		'dataType','vehicle_brands'
	);
$$
  LANGUAGE sql VOLATILE COST 100;
	




