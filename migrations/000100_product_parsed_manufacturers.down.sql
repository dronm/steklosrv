BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'productBrandArticle.create',
	'productBrandArticle.list',
	'productBrandArticle.detail',
	'productBrandArticle.update',
	'productBrandArticle.delete'
);

DELETE FROM public.permissions
WHERE code IN (
	'productBrandArticle.create',
	'productBrandArticle.list',
	'productBrandArticle.detail',
	'productBrandArticle.update',
	'productBrandArticle.delete'
);

DELETE FROM public.product_brand_articles
WHERE article_num IS NULL;

DROP INDEX IF EXISTS public.product_brand_articles_empty_article_uq;

ALTER TABLE public.product_brand_articles
	DROP CONSTRAINT IF EXISTS product_brand_articles_article_num_check,
	ADD CONSTRAINT product_brand_articles_article_num_check
		CHECK (btrim(article_num) <> '');

ALTER TABLE public.product_brand_articles
	ALTER COLUMN article_num SET NOT NULL;

COMMIT;
