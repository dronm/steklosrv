-- VIEW: public.vehicle_groups_list
DROP VIEW public.vehicle_groups_list;

CREATE OR REPLACE VIEW public.vehicle_groups_list AS
SELECT
	t.id,
	vm.vehicle_brand_id,
	vehicle_brands_ref(vb) AS vehicle_brand,
	t.vehicle_model_id,
	vehicle_models_ref(vm) AS vehicle_model,
	t.generation_num,
	t.generation_num_roman,
	t.generation_code,
	t.generation_num_descr_type,
	t.generation_descr_type,
	t.eurocode,
	t.article_num,
	vehicle_group_variants_ref(base_variant) AS base_variant,
	COALESCE(variant_count.cnt, 0)::int AS variant_count,
	COALESCE(body_count.cnt, 0)::int AS body_count,
	t.is_active,
	t.name_cache,
	t.created_at,
	t.updated_at
FROM public.vehicle_groups AS t
JOIN public.vehicle_models AS vm
	ON vm.id = t.vehicle_model_id
LEFT JOIN public.vehicle_brands AS vb
	ON vb.id = vm.vehicle_brand_id
LEFT JOIN public.vehicle_group_variants AS base_variant
	ON base_variant.vehicle_group_id = t.id
	AND base_variant.is_base
LEFT JOIN LATERAL (
	SELECT count(*) AS cnt
	FROM public.vehicle_group_variants v
	WHERE v.vehicle_group_id = t.id
) AS variant_count ON true
LEFT JOIN LATERAL (
	SELECT count(*) AS cnt
	FROM public.vehicle_group_variants v
	JOIN public.vehicle_group_bodies b
		ON b.vehicle_group_variant_id = v.id
	WHERE v.vehicle_group_id = t.id
) AS body_count ON true
ORDER BY vb.name, vm.name, t.generation_num NULLS LAST, t.generation_code;
