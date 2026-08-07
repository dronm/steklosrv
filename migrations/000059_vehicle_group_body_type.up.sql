BEGIN;

DROP VIEW IF EXISTS public.vehicle_group_variant_effective_bodies;
DROP VIEW IF EXISTS public.vehicle_group_bodies_list;

ALTER TABLE public.vehicle_group_bodies
	ADD COLUMN body_type_code text;

UPDATE public.vehicle_group_bodies AS b
SET body_type_code = ci.item_code
FROM public.vehicle_body_types AS vbt
JOIN public.catalogue_items AS ci
	ON ci.group_code = 'body_type'
	AND lower(btrim(ci.item_code)) = lower(btrim(vbt.name))
WHERE vbt.id = b.body_type_id;

DO $$
DECLARE
	v_unmatched text;
BEGIN
	SELECT string_agg(
		format('id=%s, name=%L', unmatched.body_type_id, unmatched.body_type_name),
		'; '
	)
	INTO v_unmatched
	FROM (
		SELECT DISTINCT
			b.body_type_id,
			vbt.name AS body_type_name
		FROM public.vehicle_group_bodies AS b
		JOIN public.vehicle_body_types AS vbt
			ON vbt.id = b.body_type_id
		WHERE b.body_type_code IS NULL
		ORDER BY b.body_type_id
		LIMIT 20
	) AS unmatched;

	IF v_unmatched IS NOT NULL THEN
		RAISE EXCEPTION
			'Cannot convert vehicle_group_bodies.body_type_id to body_type_code. Unmatched vehicle_body_types: %',
			v_unmatched
			USING HINT = 'Create matching catalogue_items rows in group body_type whose item_code equals vehicle_body_types.name, then rerun the migration.';
	END IF;
END;
$$;

ALTER TABLE public.vehicle_group_bodies
	ALTER COLUMN body_type_code SET NOT NULL,
	ADD COLUMN body_type_group_code text NOT NULL DEFAULT 'body_type',
	ADD CONSTRAINT vehicle_group_bodies_body_type_group_check
		CHECK (body_type_group_code = 'body_type');

ALTER TABLE public.vehicle_group_bodies
	ADD CONSTRAINT vehicle_group_bodies_body_type_catalogue_fk
	FOREIGN KEY (body_type_group_code, body_type_code)
	REFERENCES public.catalogue_items(group_code, item_code)
	ON DELETE RESTRICT;

CREATE INDEX vehicle_group_bodies_body_type_code_idx
	ON public.vehicle_group_bodies(body_type_code);

ALTER TABLE public.vehicle_group_bodies
	DROP COLUMN body_type_id;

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

CREATE OR REPLACE VIEW public.vehicle_group_bodies_list AS
SELECT
	t.id,
	t.vehicle_group_variant_id,
	vehicle_group_variants_ref(v) AS vehicle_group_variant,
	vehicle_groups_ref(gr) AS vehicle_group,
	t.body_type_code,
	json_build_object(
		'keys', json_build_object(
			'group_code', bt.group_code,
			'item_code', bt.item_code
		),
		'descr', bt.item_code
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
JOIN public.catalogue_items AS bt
	ON bt.group_code = 'body_type'
	AND bt.item_code = t.body_type_code
ORDER BY gr.article_num, v.year_from, t.year_from, bt.name;

COMMIT;
