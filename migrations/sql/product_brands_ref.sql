
--DROP FUNCTION product_brands_ref(product_brands)

CREATE OR REPLACE FUNCTION product_brands_ref(product_brands)
  RETURNS json AS
$$
	SELECT 
		CASE WHEN $1 IS NULL THEN NULL
		ELSE
			json_build_object(
				'keys', json_build_object('id', $1.id),
				'descr', COALESCE(
					NULLIF(btrim($1.name), ''),
					NULLIF(btrim($1.code), ''),
					$1.id::text
				)
			)
		END ;
$$
  LANGUAGE sql VOLATILE COST 100;
	



