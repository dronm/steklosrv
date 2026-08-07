BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'productFieldOverride.create',
	'productFieldOverride.list',
	'productFieldOverride.detail',
	'productFieldOverride.update',
	'productFieldOverride.delete',
	'productFeatureOverride.create',
	'productFeatureOverride.list',
	'productFeatureOverride.detail',
	'productFeatureOverride.update',
	'productFeatureOverride.delete'
);

DELETE FROM public.permissions
WHERE code IN (
	'productFieldOverride.create',
	'productFieldOverride.list',
	'productFieldOverride.detail',
	'productFieldOverride.update',
	'productFieldOverride.delete',
	'productFeatureOverride.create',
	'productFeatureOverride.list',
	'productFeatureOverride.detail',
	'productFeatureOverride.update',
	'productFeatureOverride.delete'
);

DROP TABLE IF EXISTS public.product_feature_overrides;
DROP TABLE IF EXISTS public.product_field_overrides;

ALTER TABLE public.product_brand_articles
	DROP COLUMN IF EXISTS is_placeholder,
	DROP COLUMN IF EXISTS source;

DROP TYPE IF EXISTS public.product_brand_article_sources;

COMMIT;
