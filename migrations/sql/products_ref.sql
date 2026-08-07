-- Function: public.products_ref(products)

-- DROP FUNCTION public.products_ref(products);

CREATE OR REPLACE FUNCTION public.products_ref(public.products)
RETURNS json AS
$BODY$
	SELECT json_build_object(
		'keys', json_build_object(
			'id', $1.id
		),
		'descr', COALESCE(
			NULLIF($1.description, ''),
			NULLIF($1.eurocode, ''),
			$1.id::text
		),
		'dataType', 'products'
	);
$BODY$
LANGUAGE sql VOLATILE
COST 100;
