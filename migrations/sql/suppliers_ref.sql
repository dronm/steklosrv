
--DROP FUNCTION suppliers_ref(suppliers)

CREATE OR REPLACE FUNCTION suppliers_ref(suppliers)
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
				'dataType','suppliers'
			)
		END IF;
$$
  LANGUAGE sql VOLATILE COST 100;
	



