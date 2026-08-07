BEGIN;

DROP VIEW IF EXISTS public.vehicle_group_variant_effective_bodies;
DROP VIEW IF EXISTS public.vehicle_group_bodies_list;

ALTER TABLE public.vehicle_group_bodies
	ADD COLUMN body_type_id int;

INSERT INTO public.vehicle_body_types (
	name,
	name_full,
	is_active
)
SELECT DISTINCT
	ci.item_code,
	ci.name,
	ci.is_active
FROM public.vehicle_group_bodies AS b
JOIN public.catalogue_items AS ci
	ON ci.group_code = 'body_type'
	AND ci.item_code = b.body_type_code
ON CONFLICT (lower(name)) DO NOTHING;

UPDATE public.vehicle_group_bodies AS b
SET body_type_id = vbt.id
FROM public.vehicle_body_types AS vbt
WHERE lower(btrim(vbt.name)) = lower(btrim(b.body_type_code));

DO $$
DECLARE
	v_unmatched text;
BEGIN
	SELECT string_agg(quote_literal(body_type_code), ', ')
	INTO v_unmatched
	FROM (
		SELECT DISTINCT body_type_code
		FROM public.vehicle_group_bodies
		WHERE body_type_id IS NULL
		ORDER BY body_type_code
		LIMIT 20
	) AS unmatched;

	IF v_unmatched IS NOT NULL THEN
		RAISE EXCEPTION
			'Cannot restore vehicle_group_bodies.body_type_id. Unmatched body_type_code values: %',
			v_unmatched;
	END IF;
END;
$$;

ALTER TABLE public.vehicle_group_bodies
	ALTER COLUMN body_type_id SET NOT NULL,
	ADD CONSTRAINT vehicle_group_bodies_body_type_id_fkey
		FOREIGN KEY (body_type_id)
		REFERENCES public.vehicle_body_types(id);

CREATE INDEX vehicle_group_bodies_body_type_id_idx
	ON public.vehicle_group_bodies(body_type_id);

ALTER TABLE public.vehicle_group_bodies
	DROP CONSTRAINT vehicle_group_bodies_body_type_catalogue_fk,
	DROP COLUMN body_type_group_code,
	DROP COLUMN body_type_code;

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
FROM public.vehicle_group_variants AS v
JOIN public.vehicle_group_bodies AS b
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
FROM public.vehicle_group_variant_twins AS t
JOIN public.vehicle_group_bodies AS b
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
FROM public.vehicle_group_variant_twins AS t
JOIN public.vehicle_group_bodies AS b
	ON b.vehicle_group_variant_id = t.variant_id_a;

CREATE OR REPLACE VIEW public.vehicle_group_bodies_list AS
SELECT
	t.id,
	t.vehicle_group_variant_id,
	vehicle_group_variants_ref(v) AS vehicle_group_variant,
	vehicle_groups_ref(gr) AS vehicle_group,
	t.body_type_id,
	json_build_object(
		'keys', json_build_object('id', bt.id),
		'descr', bt.name
	) AS body_type,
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
JOIN public.vehicle_body_types AS bt
	ON bt.id = t.body_type_id
ORDER BY gr.article_num, v.year_from, t.year_from, bt.name;

COMMIT;
