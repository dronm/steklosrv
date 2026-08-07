BEGIN;

DROP INDEX IF EXISTS public.products_product_source_code_uq;

ALTER TABLE public.products
	DROP CONSTRAINT IF EXISTS products_product_source_code_check,
	DROP CONSTRAINT IF EXISTS products_product_width_check,
	DROP CONSTRAINT IF EXISTS products_product_height_check,
	DROP CONSTRAINT IF EXISTS products_product_weight_check,
	DROP CONSTRAINT IF EXISTS products_features_array_check,
	DROP COLUMN IF EXISTS product_source_code,
	ALTER COLUMN product_width TYPE integer USING round(product_width)::integer,
	ALTER COLUMN product_height TYPE integer USING round(product_height)::integer,
	ALTER COLUMN product_weight TYPE integer USING round(product_weight)::integer,
	ALTER COLUMN features DROP DEFAULT,
	ALTER COLUMN features DROP NOT NULL,
	ALTER COLUMN glass_manufacturing_type_code SET NOT NULL,
	ALTER COLUMN glass_mount_type_code SET NOT NULL;

COMMIT;
