-- VIEW: public.vehicle_group_variant_twins_list

CREATE OR REPLACE VIEW public.vehicle_group_variant_twins_list AS
SELECT
	t.variant_id_a,
	t.variant_id_b,
	vehicle_group_variants_ref(variant_a) AS variant_a,
	vehicle_group_variants_ref(variant_b) AS variant_b,
	t.created_by_article_num,
	t.created_at
FROM public.vehicle_group_variant_twins AS t
JOIN public.vehicle_group_variants AS variant_a
	ON variant_a.id = t.variant_id_a
JOIN public.vehicle_group_variants AS variant_b
	ON variant_b.id = t.variant_id_b
ORDER BY variant_a.article_num, variant_b.article_num;
