BEGIN;

CREATE OR REPLACE VIEW public.vehicle_group_variant_effective_bodies AS
SELECT
	v.id AS target_variant_id,
	v.id AS source_variant_id,
	false AS is_from_twin,
	b.id AS body_id,
	b.body_type_code,
	b.series_codes,
	b.index_codes,
	b.year_from,
	b.year_to,
	b.year_range,
	b.name,
	b.descr_cache
FROM public.vehicle_group_variants AS v
JOIN public.vehicle_group_bodies AS b
	ON b.vehicle_group_variant_id = v.id

UNION ALL

SELECT
	t.variant_id_a AS target_variant_id,
	t.variant_id_b AS source_variant_id,
	true AS is_from_twin,
	b.id AS body_id,
	b.body_type_code,
	b.series_codes,
	b.index_codes,
	b.year_from,
	b.year_to,
	b.year_range,
	b.name,
	b.descr_cache
FROM public.vehicle_group_variant_twins AS t
JOIN public.vehicle_group_bodies AS b
	ON b.vehicle_group_variant_id = t.variant_id_b

UNION ALL

SELECT
	t.variant_id_b AS target_variant_id,
	t.variant_id_a AS source_variant_id,
	true AS is_from_twin,
	b.id AS body_id,
	b.body_type_code,
	b.series_codes,
	b.index_codes,
	b.year_from,
	b.year_to,
	b.year_range,
	b.name,
	b.descr_cache
FROM public.vehicle_group_variant_twins AS t
JOIN public.vehicle_group_bodies AS b
	ON b.vehicle_group_variant_id = t.variant_id_a;

CREATE OR REPLACE VIEW public.vehicle_group_effective_bodies_list AS
SELECT
	e.body_id AS id,
	e.target_variant_id AS vehicle_group_variant_id,
	public.vehicle_group_variants_ref(target_variant) AS vehicle_group_variant,
	public.vehicle_groups_ref(target_group) AS vehicle_group,
	e.source_variant_id AS source_vehicle_group_variant_id,
	public.vehicle_group_variants_ref(source_variant) AS source_vehicle_group_variant,
	source_variant.article_num AS source_article_num,
	e.is_from_twin AS is_reference,
	e.body_type_code,
	CASE
		WHEN body_type.item_code IS NULL THEN NULL
		ELSE json_build_object(
			'keys', json_build_object(
				'group_code', body_type.group_code,
				'item_code', body_type.item_code
			),
			'descr', body_type.item_code
		)
	END AS body_type,
	e.series_codes,
	e.index_codes,
	e.year_from,
	e.year_to,
	e.name,
	e.descr_cache,
	body.is_active,
	body.created_at,
	body.updated_at
FROM public.vehicle_group_variant_effective_bodies AS e
JOIN public.vehicle_group_bodies AS body
	ON body.id = e.body_id
JOIN public.vehicle_group_variants AS target_variant
	ON target_variant.id = e.target_variant_id
JOIN public.vehicle_groups AS target_group
	ON target_group.id = target_variant.vehicle_group_id
JOIN public.vehicle_group_variants AS source_variant
	ON source_variant.id = e.source_variant_id
LEFT JOIN public.catalogue_items AS body_type
	ON body_type.group_code = 'body_type'
	AND body_type.item_code = e.body_type_code
ORDER BY
	target_group.article_num,
	target_variant.year_from,
	e.is_from_twin,
	e.year_from,
	e.body_id;

COMMIT;
