BEGIN;

LOCK TABLE public.vehicle_body_types, public.vehicle_group_bodies IN SHARE ROW EXCLUSIVE MODE;
DO $$
BEGIN
	IF to_regclass('public.vehicles') IS NOT NULL THEN
		LOCK TABLE public.vehicles IN SHARE ROW EXCLUSIVE MODE;
	END IF;
END;
$$;
DROP VIEW IF EXISTS public.vehicle_group_effective_bodies_list;
DROP VIEW IF EXISTS public.vehicle_group_variant_effective_bodies;
DROP VIEW IF EXISTS public.vehicle_group_bodies_list;

ALTER TABLE public.vehicle_body_types ADD COLUMN code text;

-- Keep newly added catalogue records and their relationships on downgrade. Preserve
-- original lookup codes; restore descriptive names from their current description.
UPDATE public.vehicle_body_types AS bt
SET code = coalesce(legacy.code, bt.name)
FROM public.vehicle_body_type_165_legacy AS legacy
WHERE legacy.id = bt.id;
UPDATE public.vehicle_body_types SET code = name WHERE code IS NULL;

-- Retire only full-table uniqueness on the single name/lower(name) key.
-- Index/constraint names can differ across legacy databases. Compound, partial,
-- and other expression indexes remain untouched; dependencies are never cascaded.
DO $$
DECLARE
	v_index record;
BEGIN
	FOR v_index IN
		SELECT idx.relname AS index_name, ns.nspname AS schema_name, constraint_def.conname
		FROM pg_index AS index_def
		JOIN pg_class AS idx ON idx.oid = index_def.indexrelid
		JOIN pg_namespace AS ns ON ns.oid = idx.relnamespace
		LEFT JOIN pg_constraint AS constraint_def
			ON constraint_def.conindid = index_def.indexrelid
			AND constraint_def.conrelid = index_def.indrelid
			AND constraint_def.contype IN ('u', 'p')
		WHERE index_def.indrelid = 'public.vehicle_body_types'::regclass
			AND index_def.indisunique
			AND index_def.indnkeyatts = 1
			AND index_def.indnatts = 1
			AND index_def.indpred IS NULL
			AND pg_get_indexdef(index_def.indexrelid, 1, true) IN ('name', 'lower(name)')
			AND (constraint_def.oid IS NULL OR constraint_def.contype = 'u')
		ORDER BY index_def.indexrelid
	LOOP
		IF v_index.conname IS NOT NULL THEN
			EXECUTE format('ALTER TABLE public.vehicle_body_types DROP CONSTRAINT %I', v_index.conname);
		ELSE
			EXECUTE format('DROP INDEX %I.%I', v_index.schema_name, v_index.index_name);
		END IF;
	END LOOP;
END;
$$;

CREATE TEMP TABLE _vehicle_body_type_downgrade_names (
	id integer PRIMARY KEY,
	name text NOT NULL
) ON COMMIT DROP;
CREATE UNIQUE INDEX ON _vehicle_body_type_downgrade_names (lower(name));

-- Original master rows retain their exact descriptive names unless edited. Types
-- materialized from the mirror/seed did not previously share the master's unique
-- name constraint; choose their code label if restoring a description would clash.
INSERT INTO _vehicle_body_type_downgrade_names (id, name)
SELECT bt.id, CASE
	WHEN bt.description IS NOT DISTINCT FROM legacy.migrated_description THEN legacy.name
	ELSE coalesce(nullif(bt.description, ''), bt.name)
END
FROM public.vehicle_body_types AS bt
JOIN public.vehicle_body_type_165_legacy AS legacy ON legacy.id = bt.id
WHERE legacy.was_existing;

DO $$
DECLARE
	v_type record;
	v_name text;
	v_attempt integer;
BEGIN
	FOR v_type IN
		SELECT bt.id, bt.code, CASE
			WHEN bt.description IS NOT DISTINCT FROM legacy.migrated_description THEN legacy.name
			ELSE coalesce(nullif(bt.description, ''), bt.name)
		END AS desired_name
		FROM public.vehicle_body_types AS bt
		LEFT JOIN public.vehicle_body_type_165_legacy AS legacy ON legacy.id = bt.id
		WHERE legacy.id IS NULL OR NOT legacy.was_existing
		ORDER BY bt.id
	LOOP
		v_name := coalesce(v_type.desired_name, v_type.code);
		IF EXISTS (SELECT 1 FROM _vehicle_body_type_downgrade_names WHERE lower(name) = lower(v_name)) THEN
			v_name := v_type.code;
		END IF;
		v_attempt := 0;
		WHILE EXISTS (SELECT 1 FROM _vehicle_body_type_downgrade_names WHERE lower(name) = lower(v_name)) LOOP
			v_attempt := v_attempt + 1;
			v_name := format('%s (ID %s, %s)', v_type.code, v_type.id, v_attempt);
		END LOOP;
		INSERT INTO _vehicle_body_type_downgrade_names (id, name) VALUES (v_type.id, v_name);
	END LOOP;
END;
$$;

UPDATE public.vehicle_body_types AS bt
SET name = restored.name
FROM _vehicle_body_type_downgrade_names AS restored
WHERE restored.id = bt.id;
CREATE UNIQUE INDEX vehicle_body_types_name_idx ON public.vehicle_body_types (lower(name));

ALTER TABLE public.vehicle_body_types
	ALTER COLUMN code SET NOT NULL,
	ADD CONSTRAINT vehicle_body_types_code_key UNIQUE (code),
	ADD CONSTRAINT vehicle_body_types_code_check CHECK (btrim(code) <> '');

INSERT INTO public.catalogue_items (group_code, item_code, name, is_active)
SELECT 'body_type', code, name, is_active FROM public.vehicle_body_types
ON CONFLICT (group_code, item_code) DO NOTHING;

ALTER TABLE public.vehicle_group_bodies
	ADD COLUMN body_type_code text,
	ADD COLUMN body_type_group_code text NOT NULL DEFAULT 'body_type';
UPDATE public.vehicle_group_bodies AS b
SET body_type_code = bt.code
FROM public.vehicle_body_types AS bt
WHERE bt.id = b.vehicle_body_type_id;

DO $$
DECLARE
	v_vehicle record;
	v_type jsonb;
	v_code text;
	v_name text;
BEGIN
	IF to_regclass('public.vehicles') IS NULL THEN
		RETURN;
	END IF;
	FOR v_vehicle IN SELECT id, body FROM public.vehicles WHERE body IS NOT NULL LOOP
		v_type := v_vehicle.body -> 'body_type';
		IF v_type IS NULL OR v_type = 'null'::jsonb THEN CONTINUE; END IF;
		SELECT code, name INTO v_code, v_name FROM public.vehicle_body_types
		WHERE id::text = v_type ->> 'id';
		IF v_code IS NULL THEN
			RAISE EXCEPTION 'Cannot restore vehicle body_type code for vehicle ID %: %', v_vehicle.id, v_type;
		END IF;
		UPDATE public.vehicles
		SET body = jsonb_set(v_vehicle.body, '{body_type}',
			(v_type - 'id' - 'keys' - 'descr') || jsonb_build_object('code', v_code, 'name', v_name))
		WHERE id = v_vehicle.id;
	END LOOP;
END;
$$;

ALTER TABLE public.vehicle_group_bodies
	DROP COLUMN vehicle_body_type_id,
	ADD CONSTRAINT vehicle_group_bodies_body_type_group_check CHECK (body_type_group_code = 'body_type'),
	ADD CONSTRAINT vehicle_group_bodies_body_type_catalogue_fk
		FOREIGN KEY (body_type_group_code, body_type_code)
		REFERENCES public.catalogue_items(group_code, item_code) ON DELETE RESTRICT;
CREATE INDEX vehicle_group_bodies_body_type_code_idx ON public.vehicle_group_bodies (body_type_code);

ALTER TABLE public.vehicle_body_types
	DROP COLUMN article_code,
	DROP COLUMN title,
	DROP COLUMN description;
DROP TABLE public.vehicle_body_type_165_legacy;

DROP FUNCTION IF EXISTS public.vehicle_body_types_ref(public.catalogue_items);

-- Reference type for public.vehicle_body_types.
CREATE OR REPLACE FUNCTION public.vehicle_body_types_ref(public.vehicle_body_types)
RETURNS json AS
$$
	SELECT json_build_object(
		'keys', json_build_object(
			'id', $1.id
		),
		'descr', $1.name,
		'dataType', 'vehicle_body_types'
	);
$$
LANGUAGE sql VOLATILE COST 100;

--DROP VIEW IF EXISTS public.vehicle_group_variant_effective_bodies;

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

-- VIEW: public.vehicle_group_bodies_list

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

-- VIEW: public.vehicle_group_effective_bodies_list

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

CREATE OR REPLACE FUNCTION public.vehicle_body_text(p_body jsonb)
RETURNS text AS
$BODY$
BEGIN
	IF p_body IS NULL OR p_body = 'null'::jsonb THEN
		RETURN '';
	END IF;

	RETURN public.vehicle_compact_text(
		concat_ws(
			' ',
			nullif(p_body ->> 'code', ''),
			nullif(p_body ->> 'name', ''),
			nullif(p_body #>> '{body_type,name}', '')
		)
	);
END;
$BODY$
LANGUAGE plpgsql
IMMUTABLE;

GRANT SELECT ON public.vehicle_group_bodies_list, public.vehicle_group_variant_effective_bodies, public.vehicle_group_effective_bodies_list TO steklo;

COMMIT;
