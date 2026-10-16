-- VIEW: public.vehicle_group_bodies_list

CREATE OR REPLACE VIEW public.vehicle_group_bodies_list AS
SELECT
	t.id,
	t.vehicle_group_variant_id,
	public.vehicle_group_variants_ref(v) AS vehicle_group_variant,
	public.vehicle_groups_ref(gr) AS vehicle_group,
	t.vehicle_body_type_id,
	CASE WHEN bt.id IS NULL THEN NULL ELSE public.vehicle_body_types_ref(bt) END AS body_type,
	t.series_codes,
	t.index_codes,
	t.year_from,
	t.year_to,
	t.name,
	t.descr_cache,
	t.is_active,
	t.created_at,
	t.updated_at
FROM public.vehicle_group_bodies AS t
JOIN public.vehicle_group_variants AS v
	ON v.id = t.vehicle_group_variant_id
JOIN public.vehicle_groups AS gr
	ON gr.id = v.vehicle_group_id
LEFT JOIN public.vehicle_body_types AS bt
	ON bt.id = t.vehicle_body_type_id
ORDER BY
	gr.article_num,
	v.year_from,
	t.year_from,
	bt.name NULLS LAST,
	t.id;
