BEGIN;

DROP VIEW IF EXISTS public.products_agc_list;

CREATE VIEW public.products_agc_list AS
	SELECT
		t.agc_code
		,t.attrs->>'name' AS name
		,t.updated_at
		,t.attrs->'image' AS images
		,t.search_column
		,t.is_new
		,t.processed
	FROM public.products_agc AS t
	ORDER BY t.agc_code;

COMMIT;
