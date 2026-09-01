BEGIN;

-- Collapse type-specific duplicates back to one row per code before restoring
-- the historical code-only uniqueness. Preserve the row that existed before
-- migration 000126 for each code introduced as a duplicate by brands.xlsx.
CREATE TEMP TABLE product_brand_collapse_000126 (
	duplicate_id integer PRIMARY KEY,
	survivor_id integer NOT NULL
) ON COMMIT DROP;

WITH ranked AS (
	SELECT
		brand.id,
		brand.code,
		first_value(brand.id) OVER (
			PARTITION BY brand.code
			ORDER BY
				CASE
					WHEN brand.code = 'AGC'
						AND brand.glass_manufacturing_type_code = 'laminated' THEN 0
					WHEN brand.code IN ('Benson', 'ОСС-кант', 'Olimpia')
						AND brand.glass_manufacturing_type_code = 'tempered' THEN 0
					ELSE 1
				END,
				brand.id
		) AS survivor_id
	FROM public.product_brands AS brand
)
INSERT INTO product_brand_collapse_000126 (duplicate_id, survivor_id)
SELECT id, survivor_id
FROM ranked
WHERE id <> survivor_id;

UPDATE public.products AS product
SET product_brand_id = collapse.survivor_id
FROM product_brand_collapse_000126 AS collapse
WHERE product.product_brand_id = collapse.duplicate_id;

UPDATE public.products AS product
SET original_product_brand_id = collapse.survivor_id
FROM product_brand_collapse_000126 AS collapse
WHERE product.original_product_brand_id = collapse.duplicate_id;

UPDATE public.original_manufactures AS manufacture
SET product_brand_id = collapse.survivor_id
FROM product_brand_collapse_000126 AS collapse
WHERE manufacture.product_brand_id = collapse.duplicate_id;

-- Remove duplicate article rows that would collide after remapping.
DELETE FROM public.product_brand_articles AS duplicate
USING product_brand_collapse_000126 AS collapse
WHERE duplicate.product_brand_id = collapse.duplicate_id
	AND EXISTS (
		SELECT 1
		FROM public.product_brand_articles AS survivor
		WHERE survivor.product_id = duplicate.product_id
			AND survivor.product_brand_id = collapse.survivor_id
			AND survivor.article_num IS NOT DISTINCT FROM duplicate.article_num
	);

UPDATE public.product_brand_articles AS article
SET product_brand_id = collapse.survivor_id
FROM product_brand_collapse_000126 AS collapse
WHERE article.product_brand_id = collapse.duplicate_id;

DELETE FROM public.eurocode_feature_rules AS duplicate
USING product_brand_collapse_000126 AS collapse
WHERE duplicate.product_brand_id = collapse.duplicate_id
	AND EXISTS (
		SELECT 1
		FROM public.eurocode_feature_rules AS survivor
		WHERE survivor.feature_code = duplicate.feature_code
			AND survivor.token_type = duplicate.token_type
			AND survivor.token = duplicate.token
			AND survivor.product_kind_code IS NOT DISTINCT FROM duplicate.product_kind_code
			AND survivor.product_brand_id = collapse.survivor_id
	);

UPDATE public.eurocode_feature_rules AS rule
SET product_brand_id = collapse.survivor_id
FROM product_brand_collapse_000126 AS collapse
WHERE rule.product_brand_id = collapse.duplicate_id;

DELETE FROM public.product_brands AS brand
USING product_brand_collapse_000126 AS collapse
WHERE brand.id = collapse.duplicate_id;

ALTER TABLE public.product_brands
	DROP CONSTRAINT IF EXISTS product_brands_code_glass_manufacturing_type_key,
	DROP CONSTRAINT IF EXISTS product_brands_feature_check,
	DROP COLUMN IF EXISTS feature,
	ADD CONSTRAINT product_brands_code_key UNIQUE (code);

CREATE OR REPLACE FUNCTION public.product_brands_ref(public.product_brands)
RETURNS json AS
$$
	SELECT
		CASE WHEN $1 IS NULL THEN NULL
		ELSE
			json_build_object(
				'keys', json_build_object('id', $1.id),
				'descr', COALESCE(
					NULLIF(btrim($1.name), ''),
					NULLIF(btrim($1.code), ''),
					$1.id::text
				)
			)
		END;
$$
LANGUAGE sql VOLATILE COST 100;

COMMIT;
