BEGIN;

-- A rollback restores the previous schema with one synthetic revision per
-- card. Discarded content history cannot be recovered by a down migration.
LOCK TABLE public.site_cards, public.site_card_assets IN ACCESS EXCLUSIVE MODE;

DROP TRIGGER site_cards_protect_identity ON public.site_cards;

ALTER TABLE public.site_cards
	ADD COLUMN current_revision bigint NOT NULL DEFAULT 0 CHECK (current_revision >= 0),
	ADD COLUMN published_revision bigint,
	ADD COLUMN published_is_outdated boolean NOT NULL DEFAULT false;

CREATE TABLE public.site_card_revisions (
	site_card_id integer NOT NULL REFERENCES public.site_cards(id) ON DELETE RESTRICT,
	revision bigint NOT NULL CHECK (revision > 0),
	contract_version integer NOT NULL CHECK (contract_version > 0),
	generated_at timestamptz NOT NULL,
	created_at timestamptz NOT NULL DEFAULT now(),
	content_hash char(64) NOT NULL CHECK (content_hash ~ '^[0-9a-f]{64}$'),
	snapshot jsonb NOT NULL,
	PRIMARY KEY (site_card_id, revision),
	CONSTRAINT site_card_revisions_snapshot_check CHECK (
		jsonb_typeof(snapshot) = 'object'
		AND (snapshot -> 'contract_version' IS NOT DISTINCT FROM to_jsonb(contract_version))
		AND CASE WHEN jsonb_typeof(snapshot -> 'cards') = 'array'
			THEN jsonb_array_length(snapshot -> 'cards') = 1 ELSE false END
		AND jsonb_typeof(snapshot #> '{cards,0}') = 'object'
	)
);

CREATE TABLE public.site_card_revision_assets (
	site_card_id integer NOT NULL,
	revision bigint NOT NULL,
	media_asset_id text NOT NULL REFERENCES public.media_assets(id) ON DELETE RESTRICT,
	stored_path text NOT NULL,
	preview_path text,
	checksum_sha256 text NOT NULL CHECK (checksum_sha256 ~ '^[0-9a-f]{64}$'),
	PRIMARY KEY (site_card_id, revision, media_asset_id),
	CONSTRAINT site_card_revision_assets_revision_fk
		FOREIGN KEY (site_card_id, revision)
		REFERENCES public.site_card_revisions(site_card_id, revision) ON DELETE RESTRICT
);

CREATE INDEX site_card_revision_assets_asset_idx
	ON public.site_card_revision_assets(media_asset_id);

INSERT INTO public.site_card_revisions (
	site_card_id, revision, contract_version, generated_at, created_at, content_hash, snapshot
)
SELECT id, 1, contract_version, generated_at, updated_at, content_hash, content
FROM public.site_cards;

INSERT INTO public.site_card_revision_assets (
	site_card_id, revision, media_asset_id, stored_path, preview_path, checksum_sha256
)
SELECT site_card_id, 1, media_asset_id, stored_path, preview_path, checksum_sha256
FROM public.site_card_assets;

UPDATE public.site_cards
SET current_revision = 1,
	published_revision = CASE WHEN is_published THEN 1 ELSE NULL END,
	published_is_outdated = is_published AND source_status = 'outdated';

ALTER TABLE public.site_cards
	DROP CONSTRAINT site_cards_publication_check,
	DROP CONSTRAINT site_cards_contract_version_check,
	DROP CONSTRAINT site_cards_content_hash_check,
	DROP CONSTRAINT site_cards_content_check,
	DROP COLUMN contract_version,
	DROP COLUMN generated_at,
	DROP COLUMN content_hash,
	DROP COLUMN content,
	ADD CONSTRAINT site_cards_published_revision_fk
		FOREIGN KEY (id, published_revision)
		REFERENCES public.site_card_revisions(site_card_id, revision) ON DELETE RESTRICT,
	ADD CONSTRAINT site_cards_published_revision_check CHECK (
		published_revision IS NULL OR published_revision <= current_revision
	),
	ADD CONSTRAINT site_cards_publication_check CHECK (
		NOT is_published OR (published_revision IS NOT NULL AND published_at IS NOT NULL)
	);

DROP TABLE public.site_card_assets;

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

CREATE TRIGGER site_cards_protect_identity
	BEFORE UPDATE ON public.site_cards
	FOR EACH ROW EXECUTE FUNCTION public.site_cards_protect_identity();

CREATE FUNCTION public.site_card_revisions_protect_history()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
	RAISE EXCEPTION 'Saved site card revisions and their image references are immutable' USING ERRCODE = '23514';
END;
$$;

CREATE TRIGGER site_card_revisions_protect_history
	BEFORE UPDATE OR DELETE ON public.site_card_revisions
	FOR EACH ROW EXECUTE FUNCTION public.site_card_revisions_protect_history();
CREATE TRIGGER site_card_revision_assets_protect_history
	BEFORE UPDATE OR DELETE ON public.site_card_revision_assets
	FOR EACH ROW EXECUTE FUNCTION public.site_card_revisions_protect_history();

DELETE FROM public.site_card_source_checks;
UPDATE public.site_card_source_revision SET revision = revision + 1 WHERE singleton;

UPDATE public.permissions SET description = 'View saved site cards and their revisions' WHERE code = 'siteCard.detail';
UPDATE public.permissions SET description = 'Save site card revisions from Photos variants' WHERE code = 'siteCard.save';
UPDATE public.permissions SET description = 'Publish a saved site card revision' WHERE code = 'siteCard.publish';

GRANT SELECT, INSERT ON public.site_card_revisions, public.site_card_revision_assets TO steklo;

COMMIT;
