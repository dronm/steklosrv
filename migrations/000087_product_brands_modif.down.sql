BEGIN;

ALTER TABLE public.product_brands
	DROP COLUMN IF EXISTS product_class_code_alt,
	DROP COLUMN IF EXISTS product_class_code_main,
	DROP COLUMN IF EXISTS glass_manufacturing_type_code,
	DROP COLUMN IF EXISTS production_country_id,
	DROP COLUMN IF EXISTS production_company,
	DROP COLUMN IF EXISTS country_id,
	ADD COLUMN description text
	;

COMMIT;
