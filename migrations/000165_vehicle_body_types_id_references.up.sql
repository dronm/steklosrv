BEGIN;

-- Workbook vehicle_body_types.xlsx: 40 labels, article fragments, headings and descriptions.
-- IDs and existing references are preserved. Generic/custom types remain separate records.
LOCK TABLE public.vehicle_body_types, public.vehicle_group_bodies IN SHARE ROW EXCLUSIVE MODE;

-- The old discriminator is optional, but when present it must still identify the
-- body-type namespace. Do not trust a historical CHECK constraint to be installed.
DO $$
DECLARE
	v_invalid text;
BEGIN
	IF EXISTS (
		SELECT 1 FROM pg_attribute
		WHERE attrelid = 'public.vehicle_group_bodies'::regclass
			AND attname = 'body_type_group_code' AND NOT attisdropped
	) THEN
		SELECT string_agg(format('body ID %s: group %L, code %L', id, body_type_group_code, body_type_code), '; ' ORDER BY id)
		INTO v_invalid
		FROM public.vehicle_group_bodies
		WHERE body_type_group_code IS DISTINCT FROM 'body_type';
		IF v_invalid IS NOT NULL THEN
			RAISE EXCEPTION 'Invalid legacy vehicle group body type namespace: %', v_invalid;
		END IF;
	END IF;
END;
$$;

-- The normalized group/body schema does not require the legacy vehicles table.
-- Capture its JSON references only when that table is still present; the snapshot
-- lets the catalogue merge below run against either schema without a missing relation.
CREATE TEMP TABLE _vehicle_body_type_legacy_vehicles (
	id integer PRIMARY KEY,
	body jsonb
) ON COMMIT DROP;

DO $$
BEGIN
	IF to_regclass('public.vehicles') IS NOT NULL THEN
		LOCK TABLE public.vehicles IN SHARE ROW EXCLUSIVE MODE;
		INSERT INTO _vehicle_body_type_legacy_vehicles (id, body)
		SELECT id, body FROM public.vehicles WHERE body IS NOT NULL;
	END IF;
END;
$$;

DROP VIEW IF EXISTS public.vehicle_group_effective_bodies_list;
DROP VIEW IF EXISTS public.vehicle_group_variant_effective_bodies;
DROP VIEW IF EXISTS public.vehicle_group_bodies_list;

-- Narrow migration bookkeeping makes the old code/name representation reversible.
-- It is not an application catalogue, and is removed on downgrade.
CREATE TABLE public.vehicle_body_type_165_legacy (
	id integer PRIMARY KEY,
	code text NOT NULL,
	name text NOT NULL,
	was_existing boolean NOT NULL DEFAULT true,
	migrated_description text
);

INSERT INTO public.vehicle_body_type_165_legacy (id, code, name)
SELECT id, code, name FROM public.vehicle_body_types;

ALTER TABLE public.vehicle_body_types
	ADD COLUMN article_code text,
	ADD COLUMN title text,
	ADD COLUMN description text;

CREATE TEMP TABLE _vehicle_body_type_seed (
	name text PRIMARY KEY,
	article_code text NOT NULL,
	title text NOT NULL,
	description text NOT NULL
) ON COMMIT DROP;

INSERT INTO _vehicle_body_type_seed (name, article_code, title, description)
VALUES
	('4D Sed', '4DSED', '4D седан', '(четырёхдверный седан) 4D Sed (Sedan)'),
	('6D Lim', '6DLIM', '6D лимузин', '(шестидверный лимузин) 6D Lim (Limousine) / LWB /  Sed (Sedan)'),
	('3D Hbk', '3DHBK', '3D хэтчбек', '(трёхдверный хэтчбек) 3D Hbk (Hatchback)'),
	('4D Hbk', '4DHBK', '4D хэтчбек', '(четырёхдверный ассимитричный хэтчбек) 4D Hbk (Hatchback)'),
	('5D Hbk', '5DHBK', '5D хэтчбек', '(пятидверный хэтчбек) 5D Hbk (Hatchback)'),
	('5D Lbk', '5DLBK', '5D лифтбек', '(пятидверный лифтбек/хэтчбек) 5D Lbk (Liftback) / Hbk (Hatchback)'),
	('3D CUV', '3DCUV', '3D кроссовер', '(трёхдверный кроссовер) 3D CUV (Crossover Utility Vehicle) / SUV (Sport Utility Vehicle)'),
	('5D CUV', '5DCUV', '5D кроссовер', '(пятидверный кроссовер) 5D CUV (Crossover Utility Vehicle) / SUV (Sport Utility Vehicle)'),
	('3D SUV', '3DSUV', '3D SUV', '(трёхдверный кроссовер/вседорожник) 3D SUV (Sport Utility Vehicle) / Ranger'),
	('5D SUV', '5DSUV', '5D SUV', '(пятидверный кроссовер/вседорожник) 5D SUV (Sport Utility Vehicle) / Ranger'),
	('3D BOF', '3DBOF', '3D джип', '(трёхдверный внедорожник) 3D BOF (Body on Frame) / SUV / Ranger'),
	('5D BOF', '5DBOF', '5D джип', '(пятидверный внедорожник) 5D BOF (Body on Frame) / SUV / Ranger'),
	('3D Wgn', '3DWGN', '3D универсал', '(трёхдверный универсал) 3D Wgn (Wagon) / Est (Estate) / Kombi'),
	('5D Wgn', '5DWGN', '5D универсал', '(пятидверный универсал) 5D Wgn (Wagon) / Est (Estate) / Kombi'),
	('4D MPV', '4DMPV', '4D минивэн', '(четырёхдверный компактвэн/минивэн) 4D MPV (Multi-Purpose Vehicle) / Compact van / Minivan'),
	('5D MPV', '5DMPV', '5D минивэн', '(пятидверный компактвэн/минивэн) 5D MPV (Multi-Purpose Vehicle) / Compact van / Minivan'),
	('2D Cpe', '2DCPE', '2D купе', '(двухдверное купе) 2D Cpe (Coupe)'),
	('4D Cpe', '4DCPE', '4D купе', '(четырёхдверное купе/седан) 4D Cpe (Coupe) / Sedan'),
	('2D Cbr', '2DCBR', '2D кабриолет', '(двухдверный кабриолет) 2D Cbr (Cabriolet) / Cabrio / Convertible'),
	('3D Cbr', '3DCBR', '3D кабриолет', '(трёхдверный кабриолет) 3D Cbr (Cabriolet) / Cabrio / Convertible'),
	('2D C&C', '2DC&C', '2D купе-кабрио', '(двухдверное купе/кабриолет) 2D C&C / Cpe/Cbr (Coupe/Cabriolet)'),
	('2D PUP', '2DPUP', '2D пикап', '(двухдверный пикап) 2D PUP (Pickup) / Ute (Coupé Utility)'),
	('4D PUP', '4DPUP', '4D пикап', '(четырёхдверный пикап) 4D PUP (Pickup) / Crew Cab'),
	('2D Bed', '2DBED', '2D борт', '(двухдверный грузовой пикап/бортовик) 2D Bed Truck / PUT/PCK (Pickup Truck)'),
	('2D Box', '2DBOX', '2D будка', '(двухдверный грузовик фургон/будка/каблучок) 2D Box Truck / LCV (Light Commercial Vehicle)'),
	('2D Trk', '2DTRK', '2D грузовик', '(двухдверный грузовик) 2D Trk (Truck)'),
	('4D Trk', '4DTRK', '4D грузовик', '(четырёхдверный грузовик) 4D Truck / Crew Cab'),
	('3D Van', '3DVAN', '3D фургон', '(трёхдверный фургон) 3D Van / LCV (Light Commercial Vehicle)'),
	('4D Van', '4DVAN', '4D фургон', '(четырёхдверный фургон) 4D Van / LCV (Light Commercial Vehicle)'),
	('5D Van', '5DVAN', '5D фургон', '(пятидверный фургон) 5D Van / LCV (Light Commercial Vehicle)'),
	('1D MNB', '1DMNB', '1D микроавтобус', '(микроавтобус с двухстворчатой дверью) 1D MNB (Minibus)'),
	('2D MNB', '2DMNB', '2D микроавтобус', '(двухдверный микроавтобус) 2D MNB (Minibus)'),
	('3D MNB', '3DMNB', '3D микроавтобус', '(трёхдверный микроавтобус) 3D MNB (Minibus)'),
	('4D MNB', '4DMNB', '4D микроавтобус', '(четырёхдверный микроавтобус) 4D MNB (Minibus)'),
	('5D MNB', '5DMNB', '5D микроавтобус', '(пятидверный микроавтобус) 5D MNB (Minibus)'),
	('1D BUS', '1DBUS', '1D автобус', '(автобус с одной дверью) 1D Bus'),
	('2D BUS', '2DBUS', '2D автобус', '(двухдверный автобус) 2D Bus'),
	('3D BUS', '3DBUS', '3D автобус', '(трёхдверный автобус) 3D Bus'),
	('4D BUS', '4DBUS', '4D автобус', '(четырёхдверный автобус) 4D Bus'),
	('5D BUS', '5DBUS', '5D автобус', '(пятидверный автобус) 5D Bus');

CREATE OR REPLACE FUNCTION pg_temp.vehicle_body_type_key(p_value text)
RETURNS text
LANGUAGE sql IMMUTABLE AS $$
	SELECT upper(regexp_replace(btrim(p_value), '[[:space:]]+', '', 'g'));
$$;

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

-- Import catalogue-only body types that are actually referenced by legacy data.
SELECT setval(
	pg_get_serial_sequence('public.vehicle_body_types', 'id'),
	COALESCE((SELECT max(id) FROM public.vehicle_body_types), 1),
	EXISTS (SELECT 1 FROM public.vehicle_body_types)
);

INSERT INTO public.vehicle_body_types (code, name, is_active)
SELECT ci.item_code, ci.name, ci.is_active
FROM public.catalogue_items AS ci
WHERE ci.group_code = 'body_type'
	AND (
		EXISTS (SELECT 1 FROM public.vehicle_group_bodies AS b WHERE b.body_type_code = ci.item_code)
		OR EXISTS (
			SELECT 1 FROM _vehicle_body_type_legacy_vehicles AS v
			WHERE nullif(btrim(coalesce(v.body #>> '{body_type,id}', v.body #>> '{body_type,keys,id}')), '') IS NULL
				AND (
					pg_temp.vehicle_body_type_key(coalesce(v.body #>> '{body_type,code}', v.body #>> '{body_type,keys,item_code}'))
						= pg_temp.vehicle_body_type_key(ci.item_code)
					OR lower(btrim(coalesce(v.body #>> '{body_type,name}', v.body #>> '{body_type,descr}')))
						IN (lower(btrim(ci.name)), lower(btrim(ci.item_code)))
				)
		)
	)
	AND NOT EXISTS (
		SELECT 1 FROM public.vehicle_body_types AS bt
		WHERE pg_temp.vehicle_body_type_key(bt.code) = pg_temp.vehicle_body_type_key(ci.item_code)
	);

INSERT INTO public.vehicle_body_type_165_legacy (id, code, name, was_existing)
SELECT id, code, name, false FROM public.vehicle_body_types
ON CONFLICT (id) DO NOTHING;

DO $$
DECLARE
	v_codes text;
BEGIN
	SELECT string_agg(format('%s (IDs %s)', code_key, ids), ', ' ORDER BY code_key) INTO v_codes
	FROM (
		SELECT pg_temp.vehicle_body_type_key(code) AS code_key, string_agg(id::text, ', ' ORDER BY id) AS ids
		FROM public.vehicle_body_types
		GROUP BY pg_temp.vehicle_body_type_key(code)
		HAVING count(*) > 1
	) AS ambiguous;
	IF v_codes IS NOT NULL THEN
		RAISE EXCEPTION 'Ambiguous normalized vehicle body type codes: %', v_codes;
	END IF;
END;
$$;

CREATE TEMP TABLE _vehicle_body_type_seed_ids ON COMMIT DROP AS
SELECT bt.id, seed.*
FROM public.vehicle_body_types AS bt
JOIN _vehicle_body_type_seed AS seed
	ON pg_temp.vehicle_body_type_key(seed.name) = CASE pg_temp.vehicle_body_type_key(bt.code)
		WHEN '2DCC' THEN '2DC&C'
		WHEN '2DTRUCK' THEN '2DTRK'
		WHEN '2DPICK-UP' THEN '2DPUP'
		WHEN '4DPICK-UP' THEN '4DPUP'
		ELSE pg_temp.vehicle_body_type_key(bt.code)
	END;

DO $$
DECLARE
	v_labels text;
BEGIN
	SELECT string_agg(format('%s (IDs %s)', name, ids), '; ' ORDER BY name) INTO v_labels
	FROM (
		SELECT name, string_agg(id::text, ', ' ORDER BY id) AS ids
		FROM _vehicle_body_type_seed_ids
		GROUP BY name HAVING count(*) > 1
	) AS ambiguous;
	IF v_labels IS NOT NULL THEN
		RAISE EXCEPTION 'Multiple existing vehicle body type IDs map to the same workbook label: %', v_labels;
	END IF;
END;
$$;

-- Rebuild the name index after replacing long descriptions, so label swaps cannot
-- conflict transiently. Final duplicate labels still fail and roll back the transaction.
UPDATE public.vehicle_body_types AS bt
SET name = bt.code,
	article_code = pg_temp.vehicle_body_type_key(bt.code),
	description = legacy.name
FROM public.vehicle_body_type_165_legacy AS legacy
WHERE legacy.id = bt.id;

UPDATE public.vehicle_body_types AS bt
SET name = seed.name,
	article_code = seed.article_code,
	title = seed.title,
	description = seed.description
FROM _vehicle_body_type_seed_ids AS seed
WHERE seed.id = bt.id;

INSERT INTO public.vehicle_body_types (code, name, article_code, title, description)
SELECT seed.name, seed.name, seed.article_code, seed.title, seed.description
FROM _vehicle_body_type_seed AS seed
WHERE NOT EXISTS (SELECT 1 FROM _vehicle_body_type_seed_ids AS matched WHERE matched.name = seed.name);

CREATE UNIQUE INDEX vehicle_body_types_name_idx ON public.vehicle_body_types (lower(name));

ALTER TABLE public.vehicle_body_types
	ADD CONSTRAINT vehicle_body_types_article_code_key UNIQUE (article_code),
	ADD CONSTRAINT vehicle_body_types_article_code_check CHECK (article_code IS NULL OR btrim(article_code) <> '');

UPDATE public.vehicle_body_type_165_legacy AS legacy
SET migrated_description = bt.description
FROM public.vehicle_body_types AS bt
WHERE bt.id = legacy.id;

ALTER TABLE public.vehicle_group_bodies
	ADD COLUMN vehicle_body_type_id integer;

UPDATE public.vehicle_group_bodies AS b
SET vehicle_body_type_id = bt.id
FROM public.vehicle_body_types AS bt
WHERE pg_temp.vehicle_body_type_key(bt.code) = pg_temp.vehicle_body_type_key(b.body_type_code);

DO $$
DECLARE
	v_codes text;
BEGIN
	SELECT string_agg(format('body ID %s: %L', id, body_type_code), '; ' ORDER BY id) INTO v_codes
	FROM public.vehicle_group_bodies
	WHERE body_type_code IS NOT NULL AND vehicle_body_type_id IS NULL;
	IF v_codes IS NOT NULL THEN
		RAISE EXCEPTION 'Cannot migrate vehicle group body codes to IDs: %', v_codes;
	END IF;
END;
$$;

-- Resolve legacy vehicle JSON before removing codes. No match is silently discarded.
DO $$
DECLARE
	v_vehicle record;
	v_type jsonb;
	v_id integer;
	v_matches bigint;
	v_id_text text;
	v_code text;
	v_name text;
BEGIN
	IF to_regclass('public.vehicles') IS NULL THEN
		RETURN;
	END IF;
	FOR v_vehicle IN SELECT id, body FROM _vehicle_body_type_legacy_vehicles LOOP
		v_type := v_vehicle.body -> 'body_type';
		IF v_type IS NULL OR v_type = 'null'::jsonb THEN CONTINUE; END IF;
		IF jsonb_typeof(v_type) <> 'object' THEN
			RAISE EXCEPTION 'Invalid vehicle body_type object for vehicle ID %', v_vehicle.id;
		END IF;
		v_id := NULL;
		v_id_text := nullif(btrim(coalesce(v_type ->> 'id', v_type #>> '{keys,id}')), '');
		v_code := nullif(btrim(coalesce(v_type ->> 'code', v_type #>> '{keys,item_code}')), '');
		v_name := nullif(btrim(coalesce(v_type ->> 'name', v_type ->> 'descr')), '');
		IF v_id_text IS NOT NULL THEN
			IF v_id_text !~ '^[0-9]+$' THEN
				RAISE EXCEPTION 'Invalid vehicle body type ID % for vehicle ID %', v_id_text, v_vehicle.id;
			END IF;
			SELECT id INTO v_id FROM public.vehicle_body_types WHERE id::text = v_id_text;
		ELSIF v_code IS NOT NULL THEN
			SELECT count(*), min(id) INTO v_matches, v_id FROM public.vehicle_body_types
			WHERE pg_temp.vehicle_body_type_key(code) = pg_temp.vehicle_body_type_key(v_code);
			IF v_matches <> 1 THEN v_id := NULL; END IF;
		ELSIF v_name IS NOT NULL THEN
			SELECT count(DISTINCT bt.id), min(bt.id) INTO v_matches, v_id
			FROM public.vehicle_body_types AS bt
			LEFT JOIN public.vehicle_body_type_165_legacy AS legacy ON legacy.id = bt.id
			WHERE lower(btrim(bt.name)) = lower(v_name) OR lower(btrim(legacy.name)) = lower(v_name);
			IF v_matches <> 1 THEN v_id := NULL; END IF;
		ELSE
			UPDATE public.vehicles SET body = jsonb_set(v_vehicle.body, '{body_type}', 'null'::jsonb) WHERE id = v_vehicle.id;
			CONTINUE;
		END IF;
		IF v_id IS NULL THEN
			RAISE EXCEPTION 'Cannot resolve vehicle body_type to one catalogue ID for vehicle ID %: %', v_vehicle.id, v_type;
		END IF;
		UPDATE public.vehicles
		SET body = jsonb_set(v_vehicle.body, '{body_type}',
			(v_type - 'code' - 'keys' - 'descr') || jsonb_build_object('id', bt.id, 'name', bt.name))
		FROM public.vehicle_body_types AS bt
		WHERE vehicles.id = v_vehicle.id AND bt.id = v_id;
	END LOOP;
END;
$$;

ALTER TABLE public.vehicle_group_bodies
	DROP COLUMN IF EXISTS body_type_group_code,
	DROP COLUMN body_type_code,
	ADD CONSTRAINT vehicle_group_bodies_vehicle_body_type_id_fkey
		FOREIGN KEY (vehicle_body_type_id) REFERENCES public.vehicle_body_types(id) ON DELETE RESTRICT;

CREATE INDEX vehicle_group_bodies_vehicle_body_type_id_idx
	ON public.vehicle_group_bodies (vehicle_body_type_id);

-- Dropping obsolete columns removes their own FK/check/unique constraints and
-- indexes, including installations where those objects have different names.
ALTER TABLE public.vehicle_body_types DROP COLUMN code;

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

-- Own bodies and bodies from directly merged variants, in both directions.
CREATE OR REPLACE VIEW public.vehicle_group_variant_effective_bodies AS
WITH variant_body_sources AS (
	SELECT v.id AS target_variant_id, v.id AS source_variant_id, false AS is_from_twin
	FROM public.vehicle_group_variants AS v
	UNION ALL
	SELECT t.variant_id_a, t.variant_id_b, true
	FROM public.vehicle_group_variant_twins AS t
	UNION ALL
	SELECT t.variant_id_b, t.variant_id_a, true
	FROM public.vehicle_group_variant_twins AS t
)
SELECT
	s.target_variant_id,
	s.source_variant_id,
	s.is_from_twin,
	b.id AS body_id,
	b.vehicle_body_type_id,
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

COMMENT ON VIEW public.vehicle_group_variant_effective_bodies IS
	'Own bodies plus bodies referenced bidirectionally from directly merged vehicle group variants.';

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
	e.vehicle_body_type_id,
	CASE WHEN body_type.id IS NULL THEN NULL ELSE public.vehicle_body_types_ref(body_type) END AS body_type,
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
LEFT JOIN public.vehicle_body_types AS body_type
	ON body_type.id = e.vehicle_body_type_id
ORDER BY
	target_group.article_num,
	target_variant.year_from,
	e.is_from_twin,
	e.year_from,
	e.body_id;

SELECT setval(
	pg_get_serial_sequence('public.vehicle_body_types', 'id'),
	COALESCE((SELECT max(id) FROM public.vehicle_body_types), 1),
	EXISTS (SELECT 1 FROM public.vehicle_body_types)
);

CREATE OR REPLACE FUNCTION public.vehicle_body_text(p_body jsonb)
RETURNS text AS
$BODY$
DECLARE
	v_body_type_name text;
BEGIN
	IF p_body IS NULL OR p_body = 'null'::jsonb THEN
		RETURN '';
	END IF;

	-- The ID is authoritative. Ignore a cached body_type.name after catalogue edits.
	SELECT bt.name INTO v_body_type_name
	FROM public.vehicle_body_types AS bt
	WHERE bt.id::text = p_body #>> '{body_type,id}';

	RETURN public.vehicle_compact_text(
		concat_ws(
			' ',
			nullif(p_body ->> 'code', ''),
			nullif(p_body ->> 'name', ''),
			v_body_type_name
		)
	);
END;
$BODY$
LANGUAGE plpgsql
STABLE;

GRANT SELECT ON public.vehicle_group_bodies_list, public.vehicle_group_variant_effective_bodies, public.vehicle_group_effective_bodies_list TO steklo;

COMMIT;
