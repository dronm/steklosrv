BEGIN;

ALTER TABLE public.products
	ADD COLUMN product_source_code text NOT NULL,
	ALTER COLUMN glass_manufacturing_type_code DROP NOT NULL,
	ALTER COLUMN glass_mount_type_code DROP NOT NULL,
	ALTER COLUMN product_width TYPE numeric(10, 2) USING product_width::numeric,
	ALTER COLUMN product_height TYPE numeric(10, 2) USING product_height::numeric,
	ALTER COLUMN product_weight TYPE numeric(10, 3) USING product_weight::numeric,
	ALTER COLUMN features SET DEFAULT '[]'::jsonb,
	ALTER COLUMN features SET NOT NULL;

ALTER TABLE public.products
	ADD CONSTRAINT products_product_source_code_check
		CHECK (btrim(product_source_code) <> ''),
	ADD CONSTRAINT products_product_width_check
		CHECK (product_width IS NULL OR product_width >= 0),
	ADD CONSTRAINT products_product_height_check
		CHECK (product_height IS NULL OR product_height >= 0),
	ADD CONSTRAINT products_product_weight_check
		CHECK (product_weight IS NULL OR product_weight >= 0),
	ADD CONSTRAINT products_features_array_check
		CHECK (jsonb_typeof(features) = 'array');

CREATE UNIQUE INDEX products_product_source_code_uq
	ON public.products (
		product_source,
		product_source_code
	);

COMMIT;
