
--DROP FUNCTION countries_ref(countries)

CREATE OR REPLACE FUNCTION countries_ref(countries)
  RETURNS json AS
$$
	SELECT json_build_object(
		'keys',json_build_object(
			'id',$1.id    
			),	
		'descr',$1.name,
		'dataType','countries'
	);
$$
  LANGUAGE sql VOLATILE COST 100;
	


