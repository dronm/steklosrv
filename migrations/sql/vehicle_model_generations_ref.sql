--Refrerece type
CREATE OR REPLACE FUNCTION vehicle_model_generations_ref(vehicle_model_generations)
  RETURNS json AS
$$
	SELECT json_build_object(
		'keys',json_build_object(
			'id',$1.id    
			),	
		'descr',$1.generation_num || coalesce($1.year_from::text,'') || coalesce('-'||$1.year_to::text,''),
		'dataType','vehicle_model_generations'
	);
$$
  LANGUAGE sql VOLATILE COST 100;
	


