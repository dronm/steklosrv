BEGIN;

CREATE TABLE public.vehicle_group_variant_twins (
	variant_id_a int NOT NULL REFERENCES public.vehicle_group_variants(id) ON DELETE CASCADE,
	variant_id_b int NOT NULL REFERENCES public.vehicle_group_variants(id) ON DELETE CASCADE,

	created_by_article_num text,
	created_at timestamptz NOT NULL DEFAULT now(),

	PRIMARY KEY (variant_id_a, variant_id_b),

	CONSTRAINT vehicle_group_variant_twins_order_check CHECK (
		variant_id_a < variant_id_b
	)
);

CREATE INDEX vehicle_group_variant_twins_variant_id_b_idx
	ON public.vehicle_group_variant_twins(variant_id_b);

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
	v_a int;
	v_b int;
BEGIN
	SELECT id
	INTO v_target_id
	FROM public.vehicle_group_variants
	WHERE article_num = p_target_article_num;

	IF v_target_id IS NULL THEN
		RAISE EXCEPTION 'Vehicle group variant with article_num % not found', p_target_article_num;
	END IF;

	SELECT id
	INTO v_other_id
	FROM public.vehicle_group_variants
	WHERE article_num = p_other_article_num;

	IF v_other_id IS NULL THEN
		SELECT v.id
		INTO v_other_id
		FROM public.vehicle_groups g
		JOIN public.vehicle_group_variants v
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
	ON CONFLICT DO NOTHING;
END;
$$;

CREATE OR REPLACE VIEW public.vehicle_group_variant_effective_bodies AS
SELECT
	v.id AS target_variant_id,
	v.id AS source_variant_id,
	false AS is_from_twin,
	b.id AS body_id,
	b.body_type_id,
	b.series_codes,
	b.index_codes,
	b.year_from,
	b.year_to,
	b.year_range,
	b.name,
	b.descr_cache
FROM public.vehicle_group_variants v
JOIN public.vehicle_group_bodies b
	ON b.vehicle_group_variant_id = v.id

UNION ALL

SELECT
	t.variant_id_a AS target_variant_id,
	t.variant_id_b AS source_variant_id,
	true AS is_from_twin,
	b.id AS body_id,
	b.body_type_id,
	b.series_codes,
	b.index_codes,
	b.year_from,
	b.year_to,
	b.year_range,
	b.name,
	b.descr_cache
FROM public.vehicle_group_variant_twins t
JOIN public.vehicle_group_bodies b
	ON b.vehicle_group_variant_id = t.variant_id_b

UNION ALL

SELECT
	t.variant_id_b AS target_variant_id,
	t.variant_id_a AS source_variant_id,
	true AS is_from_twin,
	b.id AS body_id,
	b.body_type_id,
	b.series_codes,
	b.index_codes,
	b.year_from,
	b.year_to,
	b.year_range,
	b.name,
	b.descr_cache
FROM public.vehicle_group_variant_twins t
JOIN public.vehicle_group_bodies b
	ON b.vehicle_group_variant_id = t.variant_id_a;

COMMIT;
