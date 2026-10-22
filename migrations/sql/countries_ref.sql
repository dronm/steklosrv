
--DROP FUNCTION countries_ref(countries)

CREATE OR REPLACE FUNCTION countries_ref(countries)
  RETURNS json AS
$$
	SELECT 
		CASE WHEN $1 IS NULL THEN NULL
		ELSE
			json_build_object(
				'keys',json_build_object(
					'id',$1.id    
					),	
				'descr',$1.name,
				'dataType','countries'
			)
		END;
$$
  LANGUAGE sql VOLATILE COST 100;
	


