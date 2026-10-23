BEGIN;

-- Keep any user-created menu entries intact; mark their route unavailable instead.
UPDATE public.application_routes
SET is_active = false, menu_available = false
WHERE name = 'glassFeatureTitleVariants';

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'glassFeatureTitleVariant.create',
	'glassFeatureTitleVariant.list',
	'glassFeatureTitleVariant.detail',
	'glassFeatureTitleVariant.update',
	'glassFeatureTitleVariant.delete'
);

DELETE FROM public.permissions
WHERE code IN (
	'glassFeatureTitleVariant.create',
	'glassFeatureTitleVariant.list',
	'glassFeatureTitleVariant.detail',
	'glassFeatureTitleVariant.update',
	'glassFeatureTitleVariant.delete'
);

DROP VIEW public.glass_feature_title_variants_list;
DROP TABLE public.glass_feature_title_variants;

COMMIT;
