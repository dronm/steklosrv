BEGIN;

ALTER TABLE public.vehicle_group_bodies
	ALTER COLUMN body_type_code DROP NOT NULL;

CREATE OR REPLACE VIEW public.vehicle_group_bodies_list AS
SELECT
	t.id,
	t.vehicle_group_variant_id,
	public.vehicle_group_variants_ref(v) AS vehicle_group_variant,
	public.vehicle_groups_ref(gr) AS vehicle_group,
	t.body_type_code,
	CASE
		WHEN bt.item_code IS NULL THEN NULL
		ELSE json_build_object(
			'keys', json_build_object(
				'group_code', bt.group_code,
				'item_code', bt.item_code
			),
			'descr', bt.item_code
		)
	END AS body_type,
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
LEFT JOIN public.catalogue_items AS bt
	ON bt.group_code = 'body_type'
	AND bt.item_code = t.body_type_code
ORDER BY
	gr.article_num,
	v.year_from,
	t.year_from,
	bt.name NULLS LAST,
	t.id;

COMMIT;
