CREATE OR REPLACE FUNCTION product_parsers_ref(product_parsers)
  RETURNS json AS
$$
	SELECT json_build_object(
		'keys',json_build_object(
			'id',$1.id    
			),	
		'descr',$1.id,
		'dataType','product_parsers'
	);
$$
  LANGUAGE sql VOLATILE COST 100;
	

