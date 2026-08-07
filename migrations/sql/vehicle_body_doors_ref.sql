--Refrerece type
--DROP FUNCTION vehicle_body_doors_ref(vehicle_body_doors);

CREATE OR REPLACE FUNCTION vehicle_body_doors_ref(vehicle_body_doors)
  RETURNS json AS
$$
	SELECT json_build_object(
		'keys',json_build_object(
			'id',$1.id    
		),	
		'descr',$1.name,
		'dataType','vehicle_body_doors'
	);
$$
  LANGUAGE sql VOLATILE COST 100;
	


