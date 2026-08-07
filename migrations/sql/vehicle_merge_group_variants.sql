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
