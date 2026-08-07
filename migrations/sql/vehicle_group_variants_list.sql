-- VIEW: public.vehicle_group_variants_list

CREATE OR REPLACE VIEW public.vehicle_group_variants_list AS
SELECT
	t.id,
	t.vehicle_group_id,
	vehicle_groups_ref(gr) AS vehicle_group,
	t.article_num,
	t.is_base,
	t.year_from,
	t.year_to,
	t.region_code,
	region.name AS region_name,
	t.restyling_num,
	COALESCE(body_count.cnt, 0)::int AS body_count,
	COALESCE(twin_count.cnt, 0)::int AS twin_count,
	t.name_cache,
	t.is_active,
	t.created_at,
	t.updated_at,
	region.short_name AS region_short_name
FROM public.vehicle_group_variants AS t
JOIN public.vehicle_groups AS gr
	ON gr.id = t.vehicle_group_id
LEFT JOIN public.catalogue_items AS region
	ON region.group_code = 'vehicle_region'
	AND region.item_code = t.region_code
LEFT JOIN LATERAL (
	SELECT count(*) AS cnt
	FROM public.vehicle_group_bodies b
	WHERE b.vehicle_group_variant_id = t.id
) AS body_count ON true
LEFT JOIN LATERAL (
	SELECT count(*) AS cnt
	FROM public.vehicle_group_variant_twins tw
	WHERE tw.variant_id_a = t.id
		OR tw.variant_id_b = t.id
) AS twin_count ON true
ORDER BY gr.article_num, t.is_base DESC, t.year_from, t.restyling_num;
