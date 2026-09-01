BEGIN;

ALTER TABLE public.product_brands
	RENAME COLUMN feature TO brand_group_id;

ALTER TABLE public.product_brands
	DROP CONSTRAINT IF EXISTS product_brands_feature_check;

ALTER TABLE public.product_brands
	ADD CONSTRAINT product_brands_brand_group_id_fkey
		FOREIGN KEY (brand_group_id)
		REFERENCES public.product_brand_groups (id);

COMMENT ON COLUMN public.product_brands.brand_group_id IS
	'Product brand group. Values migrated unchanged from the former feature column.';

COMMIT;
