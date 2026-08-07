BEGIN;

CREATE OR REPLACE FUNCTION public.vehicle_merge_group_variants(
	p_target_article_num text,
	p_other_article_num text
)
RETURNS void
LANGUAGE plpgsql
AS $$
DECLARE
	v_target_id int;
	v_other_id int;
	v_match_count bigint;
	v_a int;
	v_b int;
BEGIN
	SELECT count(*), min(id)
	INTO v_match_count, v_target_id
	FROM public.vehicle_group_variants
	WHERE article_num = p_target_article_num;

	IF v_match_count > 1 THEN
		RAISE EXCEPTION 'Vehicle group variant article_num % is ambiguous', p_target_article_num;
	END IF;

	IF v_target_id IS NULL THEN
		SELECT v.id
		INTO v_target_id
		FROM public.vehicle_groups AS g
		JOIN public.vehicle_group_variants AS v
			ON v.vehicle_group_id = g.id
			AND v.is_base
		WHERE g.article_num = p_target_article_num;
	END IF;

	IF v_target_id IS NULL THEN
		RAISE EXCEPTION 'Vehicle group or variant with article_num % not found', p_target_article_num;
	END IF;

	SELECT count(*), min(id)
	INTO v_match_count, v_other_id
	FROM public.vehicle_group_variants
	WHERE article_num = p_other_article_num;

	IF v_match_count > 1 THEN
		RAISE EXCEPTION 'Vehicle group variant article_num % is ambiguous', p_other_article_num;
	END IF;

	IF v_other_id IS NULL THEN
		SELECT v.id
		INTO v_other_id
		FROM public.vehicle_groups AS g
		JOIN public.vehicle_group_variants AS v
			ON v.vehicle_group_id = g.id
			AND v.is_base
		WHERE g.article_num = p_other_article_num;
	END IF;

	IF v_other_id IS NULL THEN
		RAISE EXCEPTION 'Vehicle group or variant with article_num % not found', p_other_article_num;
	END IF;

	IF v_target_id = v_other_id THEN
		RAISE EXCEPTION 'Cannot merge vehicle variant with itself';
	END IF;

	v_a := LEAST(v_target_id, v_other_id);
	v_b := GREATEST(v_target_id, v_other_id);

	INSERT INTO public.vehicle_group_variant_twins (
		variant_id_a,
		variant_id_b,
		created_by_article_num
	)
	VALUES (
		v_a,
		v_b,
		p_other_article_num
	)
	ON CONFLICT (variant_id_a, variant_id_b) DO NOTHING;
END;
$$;

CREATE OR REPLACE VIEW public.vehicle_group_variant_effective_bodies AS
WITH variant_body_sources AS (
	SELECT
		v.id AS target_variant_id,
		v.id AS source_variant_id,
		false AS is_from_twin
	FROM public.vehicle_group_variants AS v

	UNION ALL

	SELECT
		t.variant_id_a AS target_variant_id,
		t.variant_id_b AS source_variant_id,
		true AS is_from_twin
	FROM public.vehicle_group_variant_twins AS t

	UNION ALL

	SELECT
		t.variant_id_b AS target_variant_id,
		t.variant_id_a AS source_variant_id,
		true AS is_from_twin
	FROM public.vehicle_group_variant_twins AS t
)
SELECT
	s.target_variant_id,
	s.source_variant_id,
	s.is_from_twin,
	b.id AS body_id,
	b.body_type_code,
	b.series_codes,
	b.index_codes,
	b.year_from,
	b.year_to,
	b.year_range,
	b.name,
	b.descr_cache
FROM variant_body_sources AS s
JOIN public.vehicle_group_bodies AS b
	ON b.vehicle_group_variant_id = s.source_variant_id;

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

COMMENT ON VIEW public.vehicle_group_variant_effective_bodies IS
	'Own bodies plus bodies referenced bidirectionally from directly merged vehicle group variants.';

COMMIT;
