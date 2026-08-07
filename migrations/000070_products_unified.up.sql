BEGIN;

ALTER TABLE public.products
	ADD COLUMN eurocode text,
	ADD COLUMN brand_id integer REFERENCES public.product_brands(id),
	ADD COLUMN product_class_id integer REFERENCES public.product_classes(id),
	ADD COLUMN features jsonb NOT NULL DEFAULT '{}'::jsonb,
	ADD COLUMN feature_summary text NOT NULL DEFAULT '',
	ADD COLUMN name text NOT NULL DEFAULT '';

ALTER TABLE public.products
	ADD CONSTRAINT products_eurocode_check CHECK (
		eurocode IS NULL
		OR btrim(eurocode) <> ''
	),
	ADD CONSTRAINT products_features_check CHECK (
		jsonb_typeof(features) = 'object'
	);

UPDATE public.products
SET product_class_id = (
	SELECT pc.id
	FROM public.product_classes AS pc
	WHERE pc.code = 'OEM'
);

UPDATE public.products AS p
SET
	eurocode = NULLIF(upper(btrim(pa.attrs->>'euro_code')), ''),
	brand_id = pb.id,
	name = COALESCE(NULLIF(btrim(pa.attrs->>'name'), ''), '')
FROM public.products_agc AS pa
LEFT JOIN public.product_brands AS pb
	ON pb.code = upper(btrim(pa.attrs->>'producer'))
WHERE pa.agc_code = p.agc_code;

-- products_ref previously used products.agc_code. Replace it before dropping
-- that column so dependent views continue to work.
CREATE OR REPLACE FUNCTION public.products_ref(public.products)
RETURNS json AS
$BODY$
	SELECT json_build_object(
		'keys', json_build_object(
			'id', $1.id
		),
		'descr', COALESCE(
			NULLIF($1.name, ''),
			NULLIF($1.eurocode, ''),
			$1.id::text
		),
		'dataType', 'products'
	);
$BODY$
LANGUAGE sql VOLATILE
COST 100;

DROP INDEX IF EXISTS public.products_agc_code_idx;

ALTER TABLE public.products
	DROP COLUMN agc_code;

CREATE INDEX products_eurocode_idx
	ON public.products USING btree (eurocode);

CREATE INDEX products_brand_id_idx
	ON public.products USING btree (brand_id);

CREATE INDEX products_product_class_id_idx
	ON public.products USING btree (product_class_id);

CREATE INDEX products_features_gin_idx
	ON public.products USING gin (features);

COMMIT;
