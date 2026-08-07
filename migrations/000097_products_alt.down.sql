BEGIN;

	DROP TABLE IF EXISTS product_brand_articles;

	ALTER TABLE products
		DROP CONSTRAINT IF EXISTS products_primary_original_num_check,
		DROP CONSTRAINT IF EXISTS products_original_product_brand_id_fkey,
		DROP COLUMN IF EXISTS processing_comment,
		DROP COLUMN IF EXISTS source_original_nums,
		DROP COLUMN IF EXISTS normalized_original_nums,
		DROP COLUMN IF EXISTS primary_original_num,
		DROP COLUMN IF EXISTS original_product_brand_id;

COMMIT;
