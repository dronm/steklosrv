BEGIN;

ALTER TABLE public.product_brand_articles
	ALTER COLUMN article_num DROP NOT NULL;

ALTER TABLE public.product_brand_articles
	DROP CONSTRAINT IF EXISTS product_brand_articles_article_num_check,
	ADD CONSTRAINT product_brand_articles_article_num_check
		CHECK (
			article_num IS NULL
				OR btrim(article_num) <> ''
		);

CREATE UNIQUE INDEX product_brand_articles_empty_article_uq
	ON public.product_brand_articles(product_id, product_brand_id)
	WHERE article_num IS NULL;

COMMENT ON COLUMN public.product_brand_articles.article_num IS
	'Article number for the specified glass manufacturer; NULL means that the manufacturer is prepared for later manual completion';

-- Prefer the explicit original article/manufacturer dictionary.
UPDATE public.products AS product
SET original_product_brand_id = manufacture.product_brand_id
FROM public.original_manufactures AS manufacture
WHERE manufacture.article_num = product.article_num
	AND product.original_product_brand_id IS DISTINCT FROM manufacture.product_brand_id;

-- Backfill the current AGC OEM fallback for products not covered by the dictionary.
UPDATE public.products AS product
SET original_product_brand_id = product.product_brand_id
FROM public.products_agc AS source
WHERE product.product_source = 'agc_catalogue'
	AND source.agc_code = product.product_source_code
	AND product.original_product_brand_id IS NULL
	AND source.attrs->>'name' ILIKE '%OEM%';

-- Every AGC product has its source article under its resolved current brand.
INSERT INTO public.product_brand_articles (
	product_id,
	product_brand_id,
	article_num
)
SELECT
	product.id,
	product.product_brand_id,
	product.article_num
FROM public.products AS product
WHERE product.product_source = 'agc_catalogue'
ON CONFLICT (product_id, product_brand_id, article_num) DO NOTHING;

-- Prepare commonly used alternative manufacturers for manual article entry.
WITH default_brand AS (
	SELECT brand.id
	FROM public.product_brands AS brand
	WHERE brand.code IN (
		'FYG',
		'Pilkington',
		'Sekurit',
		'Glavista'
	)
)
INSERT INTO public.product_brand_articles (
	product_id,
	product_brand_id,
	article_num
)
SELECT
	product.id,
	default_brand.id,
	NULL
FROM public.products AS product
CROSS JOIN default_brand
WHERE product.product_source = 'agc_catalogue'
	AND NOT EXISTS (
		SELECT 1
		FROM public.product_brand_articles AS article
		WHERE article.product_id = product.id
			AND article.product_brand_id = default_brand.id
	)
ON CONFLICT DO NOTHING;

INSERT INTO public.permissions (
	code,
	description
)
VALUES
	('productBrandArticle.create', 'Create product brand articles'),
	('productBrandArticle.list', 'List product brand articles'),
	('productBrandArticle.detail', 'View a product brand article'),
	('productBrandArticle.update', 'Update a product brand article'),
	('productBrandArticle.delete', 'Delete a product brand article')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.role_permissions (
	role_id,
	permission_code
)
SELECT
	'admin',
	permission.code
FROM public.permissions AS permission
WHERE permission.code IN (
	'productBrandArticle.create',
	'productBrandArticle.list',
	'productBrandArticle.detail',
	'productBrandArticle.update',
	'productBrandArticle.delete'
)
ON CONFLICT DO NOTHING;

COMMIT;
