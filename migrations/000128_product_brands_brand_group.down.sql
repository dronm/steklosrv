BEGIN;

ALTER TABLE public.product_brands
	DROP CONSTRAINT IF EXISTS product_brands_brand_group_id_fkey;

ALTER TABLE public.product_brands
	RENAME COLUMN brand_group_id TO feature;

ALTER TABLE public.product_brands
	ADD CONSTRAINT product_brands_feature_check
		CHECK (feature BETWEEN 1 AND 4);

COMMENT ON COLUMN public.product_brands.feature IS
	'Brand feature group imported from brands.xlsx; allowed values are 1 through 4';

COMMIT;
