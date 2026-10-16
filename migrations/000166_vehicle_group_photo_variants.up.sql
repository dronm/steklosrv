BEGIN;

-- Existing editable photo associations contain test data and were explicitly
-- authorized to be cleared. Media assets and AGC sources remain available.
DELETE FROM public.vehicle_group_vehicle_photos;
DELETE FROM public.vehicle_group_common_photos;

CREATE TABLE public.vehicle_group_photo_variants (
	id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	vehicle_group_id integer NOT NULL REFERENCES public.vehicle_groups(id) ON DELETE CASCADE,
	glass_kind text NOT NULL REFERENCES public.product_kinds(code) ON DELETE RESTRICT,
	logical_key text NOT NULL,
	-- Source identities are snapshots, not deletion dependencies: removing a
	-- source body, subgroup, or analogue archives its generated variants.
	source_vehicle_group_id integer NOT NULL,
	source_variant_id integer NOT NULL,
	region_code text NOT NULL DEFAULT '',
	body_type_id integer NOT NULL DEFAULT 0 CHECK (body_type_id >= 0),
	body_type_name text NOT NULL DEFAULT '',
	name text NOT NULL,
	car_name text NOT NULL,
	russian_name text NOT NULL DEFAULT '',
	year_from integer NOT NULL,
	year_to integer,
	restyling_nums integer[] NOT NULL DEFAULT '{}',
	source_body_ids integer[] NOT NULL DEFAULT '{}',
	source_variant_ids integer[] NOT NULL DEFAULT '{}',
	signature text NOT NULL,
	is_active boolean NOT NULL DEFAULT true,
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),
	UNIQUE (vehicle_group_id, glass_kind, logical_key),
	UNIQUE (vehicle_group_id, id),
	CHECK (year_to IS NULL OR year_to >= year_from)
);
CREATE INDEX vehicle_group_photo_variants_active_idx
	ON public.vehicle_group_photo_variants(vehicle_group_id,glass_kind) WHERE is_active;

ALTER TABLE public.vehicle_group_vehicle_photos
	DROP CONSTRAINT vehicle_group_vehicle_photos_pkey,
	DROP COLUMN vehicle_group_body_id,
	ADD COLUMN photo_variant_id integer NOT NULL,
	ADD PRIMARY KEY (vehicle_group_id,photo_variant_id,slot),
	ADD CONSTRAINT vehicle_group_vehicle_photos_variant_fk
		FOREIGN KEY (vehicle_group_id,photo_variant_id)
		REFERENCES public.vehicle_group_photo_variants(vehicle_group_id,id) ON DELETE CASCADE;

ALTER TABLE public.vehicle_group_common_photos
	DROP CONSTRAINT vehicle_group_common_photos_pkey,
	ADD COLUMN glass_kind text NOT NULL DEFAULT 'windshield'
		REFERENCES public.product_kinds(code) ON DELETE RESTRICT,
	ADD PRIMARY KEY (vehicle_group_id,glass_kind,slot);

ALTER TABLE public.vehicle_group_photo_settings
	ADD COLUMN selected_glass_kind text NOT NULL DEFAULT 'windshield'
		REFERENCES public.product_kinds(code) ON DELETE RESTRICT;

CREATE TABLE public.vehicle_group_photo_variant_revision (
	singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
	revision bigint NOT NULL DEFAULT 1
);
INSERT INTO public.vehicle_group_photo_variant_revision(singleton) VALUES (true);

CREATE TABLE public.vehicle_group_photo_variant_sync (
	vehicle_group_id integer NOT NULL REFERENCES public.vehicle_groups(id) ON DELETE CASCADE,
	glass_kind text NOT NULL REFERENCES public.product_kinds(code) ON DELETE CASCADE,
	source_revision bigint NOT NULL,
	PRIMARY KEY (vehicle_group_id,glass_kind)
);

CREATE FUNCTION public.vehicle_group_photo_variants_invalidate()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
	-- BEFORE STATEMENT acquires the same lock as reconciliation before source
	-- row writes. Reconciliation needs no source FOR SHARE/table locks.
	UPDATE public.vehicle_group_photo_variant_revision SET revision = revision + 1 WHERE singleton;
	RETURN NULL;
END;
$$;

CREATE TRIGGER vehicle_group_photo_variants_invalidate
	BEFORE INSERT OR UPDATE OR DELETE OR TRUNCATE ON public.vehicle_group_bodies
	FOR EACH STATEMENT EXECUTE FUNCTION public.vehicle_group_photo_variants_invalidate();
CREATE TRIGGER vehicle_group_photo_variants_invalidate
	BEFORE INSERT OR UPDATE OR DELETE OR TRUNCATE ON public.vehicle_group_variants
	FOR EACH STATEMENT EXECUTE FUNCTION public.vehicle_group_photo_variants_invalidate();
CREATE TRIGGER vehicle_group_photo_variants_invalidate
	BEFORE INSERT OR UPDATE OR DELETE OR TRUNCATE ON public.vehicle_group_variant_twins
	FOR EACH STATEMENT EXECUTE FUNCTION public.vehicle_group_photo_variants_invalidate();
CREATE TRIGGER vehicle_group_photo_variants_invalidate
	BEFORE INSERT OR UPDATE OR DELETE OR TRUNCATE ON public.vehicle_groups
	FOR EACH STATEMENT EXECUTE FUNCTION public.vehicle_group_photo_variants_invalidate();
CREATE TRIGGER vehicle_group_photo_variants_invalidate
	BEFORE INSERT OR UPDATE OR DELETE OR TRUNCATE ON public.vehicle_models
	FOR EACH STATEMENT EXECUTE FUNCTION public.vehicle_group_photo_variants_invalidate();
CREATE TRIGGER vehicle_group_photo_variants_invalidate
	BEFORE INSERT OR UPDATE OR DELETE OR TRUNCATE ON public.vehicle_brands
	FOR EACH STATEMENT EXECUTE FUNCTION public.vehicle_group_photo_variants_invalidate();
CREATE TRIGGER vehicle_group_photo_variants_invalidate
	BEFORE INSERT OR UPDATE OR DELETE OR TRUNCATE ON public.vehicle_body_types
	FOR EACH STATEMENT EXECUTE FUNCTION public.vehicle_group_photo_variants_invalidate();

GRANT SELECT,INSERT,UPDATE,DELETE ON public.vehicle_group_photo_variants,
	public.vehicle_group_photo_variant_sync TO steklo;
GRANT SELECT,UPDATE ON public.vehicle_group_photo_variant_revision TO steklo;
GRANT USAGE,SELECT ON SEQUENCE public.vehicle_group_photo_variants_id_seq TO steklo;

COMMIT;
