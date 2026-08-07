BEGIN;

DROP INDEX IF EXISTS public.products_features_gin_idx;
DROP INDEX IF EXISTS public.products_product_class_id_idx;
DROP INDEX IF EXISTS public.products_brand_id_idx;
DROP INDEX IF EXISTS public.products_eurocode_idx;

ALTER TABLE public.products
	ADD COLUMN agc_code text;

-- Restore original AGC codes whenever the source row can still be identified.
UPDATE public.products AS p
SET agc_code = (
	SELECT pa.agc_code
	FROM public.products_agc AS pa
	WHERE (
		NULLIF(upper(btrim(pa.attrs->>'euro_code')), '')
			IS NOT DISTINCT FROM p.eurocode
	)
		AND COALESCE(NULLIF(btrim(pa.attrs->>'name'), ''), '') = p.name
	ORDER BY
		pa.updated_at DESC,
		pa.agc_code
	LIMIT 1
)
WHERE p.eurocode IS NOT NULL
	OR p.name <> '';

-- Products created after migration 000070 may not originate from the AGC
-- catalogue. Give them a deterministic rollback key so the legacy NOT NULL
-- constraint can still be restored.
UPDATE public.products
SET agc_code = 'product-' || id::text
WHERE agc_code IS NULL;

ALTER TABLE public.products
	ALTER COLUMN agc_code SET NOT NULL;

CREATE INDEX products_agc_code_idx
	ON public.products USING btree (agc_code);

CREATE OR REPLACE FUNCTION public.products_ref(public.products)
RETURNS json AS
$BODY$
	SELECT json_build_object(
		'keys', json_build_object(
			'id', $1.id
		),
		'descr', $1.agc_code,
		'dataType', 'products'
	);
$BODY$
LANGUAGE sql VOLATILE
COST 100;

ALTER TABLE public.products
	DROP CONSTRAINT products_features_check,
	DROP CONSTRAINT products_eurocode_check,
	DROP COLUMN name,
	DROP COLUMN feature_summary,
	DROP COLUMN features,
	DROP COLUMN product_class_id,
	DROP COLUMN brand_id,
	DROP COLUMN eurocode;

COMMIT;
