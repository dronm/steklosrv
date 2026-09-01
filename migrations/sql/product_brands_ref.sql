--DROP FUNCTION product_brands_ref(product_brands)

CREATE OR REPLACE FUNCTION product_brands_ref(product_brands)
  RETURNS json AS
$$
	SELECT
		CASE WHEN $1 IS NULL THEN NULL
		ELSE
			json_build_object(
				'keys', json_build_object('id', $1.id),
				'descr', concat_ws(
					' — ',
					COALESCE(
						NULLIF(btrim($1.name), ''),
						NULLIF(btrim($1.code), ''),
						$1.id::text
					),
					(
						SELECT NULLIF(btrim(glass_type.name), '')
						FROM public.glass_manufacturing_types AS glass_type
						WHERE glass_type.code = $1.glass_manufacturing_type_code
					)
				)
			)
		END;
$$
  LANGUAGE sql VOLATILE COST 100;
