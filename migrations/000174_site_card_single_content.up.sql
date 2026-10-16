BEGIN;

-- Keep the content currently visible to visitors for published cards. An
-- unpublished card keeps its most recent saved content. Other copies are
-- deliberately discarded; permanent identities and publication dates survive.
LOCK TABLE public.site_cards, public.site_card_revisions,
	public.site_card_revision_assets IN ACCESS EXCLUSIVE MODE;

DROP TRIGGER site_cards_protect_identity ON public.site_cards;

ALTER TABLE public.site_cards
	ADD COLUMN contract_version integer,
	ADD COLUMN generated_at timestamptz,
	ADD COLUMN content_hash text,
	ADD COLUMN content jsonb;

CREATE TABLE public.site_card_assets (
	site_card_id integer NOT NULL REFERENCES public.site_cards(id) ON DELETE RESTRICT,
	media_asset_id text NOT NULL REFERENCES public.media_assets(id) ON DELETE RESTRICT,
	stored_path text NOT NULL,
	preview_path text,
	checksum_sha256 text NOT NULL CHECK (checksum_sha256 ~ '^[0-9a-f]{64}$'),
	PRIMARY KEY (site_card_id, media_asset_id)
);

CREATE INDEX site_card_assets_asset_idx ON public.site_card_assets(media_asset_id);

INSERT INTO public.site_card_assets (
	site_card_id, media_asset_id, stored_path, preview_path, checksum_sha256
)
SELECT asset.site_card_id, asset.media_asset_id, asset.stored_path,
	asset.preview_path, asset.checksum_sha256
FROM public.site_card_revision_assets AS asset
JOIN public.site_cards AS card ON card.id = asset.site_card_id
	AND asset.revision = CASE WHEN card.is_published
		THEN card.published_revision ELSE card.current_revision END;

UPDATE public.site_cards AS card
SET contract_version = saved.contract_version,
	generated_at = saved.generated_at,
	content_hash = saved.content_hash,
	content = saved.snapshot,
	title = COALESCE(NULLIF(saved.snapshot #>> '{cards,0,title}', ''), card.title),
	source_status = 'unknown',
	source_checked_at = NULL
FROM public.site_card_revisions AS saved
WHERE saved.site_card_id = card.id
	AND saved.revision = CASE WHEN card.is_published
		THEN card.published_revision ELSE card.current_revision END;

-- A missing saved payload must stop conversion before history is removed.
ALTER TABLE public.site_cards
	ALTER COLUMN contract_version SET NOT NULL,
	ALTER COLUMN generated_at SET NOT NULL,
	ALTER COLUMN content_hash SET NOT NULL,
	ALTER COLUMN content SET NOT NULL,
	DROP CONSTRAINT site_cards_published_revision_fk,
	DROP CONSTRAINT site_cards_published_revision_check,
	DROP CONSTRAINT site_cards_publication_check,
	DROP COLUMN current_revision,
	DROP COLUMN published_revision,
	DROP COLUMN published_is_outdated,
	ADD CONSTRAINT site_cards_contract_version_check CHECK (contract_version > 0),
	ADD CONSTRAINT site_cards_content_hash_check CHECK (content_hash ~ '^[0-9a-f]{64}$'),
	ADD CONSTRAINT site_cards_content_check CHECK (
		jsonb_typeof(content) = 'object'
		AND (content -> 'contract_version' IS NOT DISTINCT FROM to_jsonb(contract_version))
		AND CASE WHEN jsonb_typeof(content -> 'cards') = 'array'
			THEN jsonb_array_length(content -> 'cards') = 1 ELSE false END
		AND jsonb_typeof(content #> '{cards,0}') = 'object'
	),
	ADD CONSTRAINT site_cards_publication_check CHECK (
		NOT is_published OR published_at IS NOT NULL
	);

DROP TABLE public.site_card_revision_assets;
DROP TABLE public.site_card_revisions;
DROP FUNCTION public.site_card_revisions_protect_history();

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
	IF NEW.title IS DISTINCT FROM OLD.title
		OR NEW.contract_version IS DISTINCT FROM OLD.contract_version
		OR NEW.generated_at IS DISTINCT FROM OLD.generated_at
		OR NEW.content_hash IS DISTINCT FROM OLD.content_hash
		OR NEW.content IS DISTINCT FROM OLD.content
		OR NEW.is_published IS DISTINCT FROM OLD.is_published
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

-- This is a source-change cache, not card content history. Force a fresh
-- comparison because a published card may have kept an older saved payload.
DELETE FROM public.site_card_source_checks;
UPDATE public.site_card_source_revision SET revision = revision + 1 WHERE singleton;

UPDATE public.permissions SET description = 'View saved site cards' WHERE code = 'siteCard.detail';
UPDATE public.permissions SET description = 'Save or update site cards from Photos variants' WHERE code = 'siteCard.save';
UPDATE public.permissions SET description = 'Publish a saved site card' WHERE code = 'siteCard.publish';

GRANT SELECT, INSERT, UPDATE, DELETE ON public.site_card_assets TO steklo;

COMMIT;
