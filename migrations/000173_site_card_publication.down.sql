BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN ('siteCard.publish', 'siteCard.unpublish', 'siteCard.check');
DELETE FROM public.permissions
WHERE code IN ('siteCard.publish', 'siteCard.unpublish', 'siteCard.check');

DO $$
DECLARE
	source_table record;
BEGIN
	FOR source_table IN
		SELECT namespace.nspname, relation.relname
		FROM pg_catalog.pg_trigger AS source_trigger
		JOIN pg_catalog.pg_class AS relation ON relation.oid = source_trigger.tgrelid
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = relation.relnamespace
		WHERE source_trigger.tgname = 'site_card_sources_invalidate'
			AND namespace.nspname = 'public' AND NOT source_trigger.tgisinternal
	LOOP
		EXECUTE format('DROP TRIGGER site_card_sources_invalidate ON %I.%I', source_table.nspname, source_table.relname);
	END LOOP;
END;
$$;

DROP FUNCTION public.site_card_sources_invalidate();
DROP TABLE public.site_card_source_checks;
DROP TABLE public.site_card_source_revision;

-- Restore the migration-172 timestamp behavior before removing the fields
-- referenced by its publication-aware replacement.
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
	NEW.updated_at := now();
	RETURN NEW;
END;
$$;

DROP INDEX public.site_cards_publication_idx;
ALTER TABLE public.site_cards
	DROP CONSTRAINT site_cards_published_revision_fk,
	DROP CONSTRAINT site_cards_published_revision_check,
	DROP CONSTRAINT site_cards_publication_check,
	DROP CONSTRAINT site_cards_source_status_check,
	DROP COLUMN published_revision,
	DROP COLUMN is_published,
	DROP COLUMN published_at,
	DROP COLUMN unpublished_at,
	DROP COLUMN source_status,
	DROP COLUMN source_checked_at,
	DROP COLUMN published_is_outdated;

COMMIT;
