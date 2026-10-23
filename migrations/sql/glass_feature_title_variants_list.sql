CREATE OR REPLACE VIEW public.glass_feature_title_variants_list AS
SELECT
	variant.id,
	variant.glass_feature_code,
	variant.title_variant,
	variant.sort_order,
	jsonb_build_object(
		'keys', jsonb_build_object('code', feature.code),
		'descr', feature.name_short
	) AS glass_feature
FROM public.glass_feature_title_variants AS variant
JOIN public.glass_features AS feature ON feature.code = variant.glass_feature_code;
