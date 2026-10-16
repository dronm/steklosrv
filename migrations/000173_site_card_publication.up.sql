BEGIN;

-- A publication selects an immutable saved revision. Saving another draft
-- never changes the revision served by the public site.
ALTER TABLE public.site_cards
	ADD COLUMN published_revision bigint,
	ADD COLUMN is_published boolean NOT NULL DEFAULT false,
	ADD COLUMN published_at timestamptz,
	ADD COLUMN unpublished_at timestamptz,
	ADD COLUMN source_status text NOT NULL DEFAULT 'unknown',
	ADD COLUMN source_checked_at timestamptz,
	ADD COLUMN published_is_outdated boolean NOT NULL DEFAULT false,
	ADD CONSTRAINT site_cards_published_revision_fk
		FOREIGN KEY (id, published_revision)
		REFERENCES public.site_card_revisions(site_card_id, revision) ON DELETE RESTRICT,
	ADD CONSTRAINT site_cards_published_revision_check CHECK (
		published_revision IS NULL OR published_revision <= current_revision
	),
	ADD CONSTRAINT site_cards_publication_check CHECK (
		NOT is_published OR (published_revision IS NOT NULL AND published_at IS NOT NULL)
	),
	ADD CONSTRAINT site_cards_source_status_check CHECK (
		source_status IN ('unknown', 'current', 'outdated', 'removed')
	);

-- Source checks update derived metadata, not the saved/publication timestamp.
CREATE OR REPLACE FUNCTION public.site_cards_protect_identity()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
	IF NEW.id IS DISTINCT FROM OLD.id
		OR NEW.vehicle_group_id IS DISTINCT FROM OLD.vehicle_group_id
		OR NEW.glass_kind IS DISTINCT FROM OLD.glass_kind
		OR NEW.photo_variant_id IS DISTINCT FROM OLD.photo_variant_id
		OR NEW.slug IS DISTINCT FROM OLD.slug
		OR NEW.created_at IS DISTINCT FROM OLD.created_at THEN
		RAISE EXCEPTION 'Saved site card identity and slug are immutable' USING ERRCODE = '23514';
	END IF;
	IF NEW.current_revision < OLD.current_revision THEN
		RAISE EXCEPTION 'Saved site card revision cannot move backwards' USING ERRCODE = '23514';
	END IF;
	IF NEW.title IS DISTINCT FROM OLD.title
		OR NEW.current_revision IS DISTINCT FROM OLD.current_revision
		OR NEW.is_published IS DISTINCT FROM OLD.is_published
		OR NEW.published_revision IS DISTINCT FROM OLD.published_revision
		OR NEW.published_at IS DISTINCT FROM OLD.published_at
		OR NEW.unpublished_at IS DISTINCT FROM OLD.unpublished_at THEN
		NEW.updated_at := now();
	ELSE
		NEW.updated_at := OLD.updated_at;
	END IF;
	RETURN NEW;
END;
$$;

CREATE INDEX site_cards_publication_idx
	ON public.site_cards(id) WHERE is_published;

-- This counter only invalidates a cached comparison. Readers do not lock it:
-- its value and the source rows are read in the same repeatable-read snapshot.
-- A concurrent source commit then makes the following request dirty again.
CREATE TABLE public.site_card_source_revision (
	singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
	revision bigint NOT NULL DEFAULT 1 CHECK (revision > 0)
);
INSERT INTO public.site_card_source_revision(singleton) VALUES (true);

CREATE TABLE public.site_card_source_checks (
	vehicle_group_id integer NOT NULL REFERENCES public.vehicle_groups(id) ON DELETE CASCADE,
	glass_kind text NOT NULL REFERENCES public.product_kinds(code) ON DELETE CASCADE,
	source_revision bigint NOT NULL CHECK (source_revision > 0),
	checked_year integer NOT NULL CHECK (checked_year > 0),
	source_context text NOT NULL DEFAULT '',
	checked_at timestamptz NOT NULL DEFAULT now(),
	PRIMARY KEY (vehicle_group_id, glass_kind)
);

CREATE FUNCTION public.site_card_sources_invalidate()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
	-- Do not acquire the Photos source lock here. Existing edit paths may
	-- already hold group or media row locks when this statement completes.
	UPDATE public.site_card_source_revision SET revision = revision + 1 WHERE singleton;
	RETURN NULL;
END;
$$;

DO $$
DECLARE
	source_table text;
BEGIN
	FOREACH source_table IN ARRAY ARRAY[
		'vehicle_groups',
		'vehicle_group_variants',
		'vehicle_group_bodies',
		'vehicle_group_variant_twins',
		'vehicle_models',
		'vehicle_brands',
		'vehicle_body_types',
		'vehicle_regions',
		'products',
		'product_kinds',
		'product_brands',
		'product_brand_groups',
		'product_classes',
		'product_offers',
		'product_vehicle_groups',
		'product_vehicle_group_variants',
		'product_vehicle_group_bodies',
		'vehicle_group_product_distributions',
		'product_feature_parameter_values',
		'product_original_numbers',
		'product_brand_articles',
		'glass_features',
		'glass_feature_parameters',
		'glass_feature_parameter_values',
		'glass_feature_parameter_features',
		'glass_colors',
		'sun_strip_colors',
		'glass_manufacturing_types',
		'glass_mount_types',
		'glass_changes',
		'countries',
		'catalogue_items',
		'vehicle_group_variant_glass_summary_annotations',
		'vehicle_group_glass_summary_columns',
		'card_templates',
		'card_template_revisions',
		'card_template_blocks',
		'card_blocks',
		'card_block_lines',
		'marketplaces',
		'work_schedules',
		'vehicle_group_vehicle_photos',
		'vehicle_group_common_photos',
		'vehicle_group_photo_slots',
		'vehicle_group_certificate_photos',
		'media_bank_entries'
	] LOOP
		-- All sources exist after the complete migration chain. The guard
		-- also permits the reduced schemas used by integration fixtures.
		IF to_regclass(format('public.%I', source_table)) IS NOT NULL THEN
			EXECUTE format(
				'CREATE TRIGGER site_card_sources_invalidate AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE ON public.%I FOR EACH STATEMENT EXECUTE FUNCTION public.site_card_sources_invalidate()',
				source_table
			);
		END IF;
	END LOOP;
END;
$$;

-- Derived Photos caches, card identities, immutable history and comparison
-- watermarks deliberately have no invalidation trigger. Referenced image bytes
-- are already protected by saved revision assets; bank/slot changes invalidate.
INSERT INTO public.permissions(code, description)
VALUES
	('siteCard.publish', 'Publish a saved site card revision'),
	('siteCard.unpublish', 'Unpublish a site card'),
	('siteCard.check', 'Check saved site cards against current sources')
ON CONFLICT (code) DO UPDATE SET description = EXCLUDED.description;

INSERT INTO public.role_permissions(role_id, permission_code)
VALUES ('admin', 'siteCard.publish'), ('admin', 'siteCard.unpublish'), ('admin', 'siteCard.check')
ON CONFLICT DO NOTHING;

GRANT SELECT, UPDATE ON public.site_card_source_revision TO steklo;
GRANT SELECT, INSERT, UPDATE, DELETE ON public.site_card_source_checks TO steklo;

COMMIT;
