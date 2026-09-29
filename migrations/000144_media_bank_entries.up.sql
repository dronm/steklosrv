BEGIN;

CREATE TABLE public.media_bank_entries (
	code text PRIMARY KEY,
	name text NOT NULL,
	description text NOT NULL DEFAULT '',
	category_code text NOT NULL,
	media_asset_id text NOT NULL
		REFERENCES public.media_assets(id) ON DELETE RESTRICT,
	subject_year integer,
	layout_orientation text,
	format_label text NOT NULL DEFAULT '',
	is_active boolean NOT NULL DEFAULT true,
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),
	CONSTRAINT media_bank_entries_code_check
		CHECK (code ~ '^[a-z][a-z0-9_]*$'),
	CONSTRAINT media_bank_entries_name_check
		CHECK (btrim(name) <> '' AND name = btrim(name)),
	CONSTRAINT media_bank_entries_category_code_check
		CHECK (category_code ~ '^[a-z][a-z0-9_]*$'),
	CONSTRAINT media_bank_entries_subject_year_check
		CHECK (subject_year IS NULL OR subject_year BETWEEN 1 AND 9999),
	CONSTRAINT media_bank_entries_layout_orientation_check
		CHECK (layout_orientation IS NULL OR layout_orientation IN ('landscape', 'portrait', 'square'))
);

CREATE INDEX media_bank_entries_category_idx
	ON public.media_bank_entries(category_code, is_active, code);

CREATE INDEX media_bank_entries_asset_idx
	ON public.media_bank_entries(media_asset_id);

CREATE INDEX media_bank_entries_active_idx
	ON public.media_bank_entries(is_active, code);

CREATE FUNCTION public.media_bank_entries_before_update()
RETURNS trigger
LANGUAGE plpgsql
AS $function$
BEGIN
	IF NEW.code IS DISTINCT FROM OLD.code THEN
		RAISE EXCEPTION 'media bank entry code cannot be changed'
			USING ERRCODE = 'check_violation';
	END IF;
	NEW.updated_at := now();
	RETURN NEW;
END;
$function$;

CREATE TRIGGER media_bank_entries_before_update_trigger
BEFORE UPDATE ON public.media_bank_entries
FOR EACH ROW
EXECUTE FUNCTION public.media_bank_entries_before_update();

CREATE VIEW public.media_bank_entries_list AS
SELECT
	entry.code,
	entry.name,
	entry.description,
	entry.category_code,
	entry.media_asset_id,
	entry.subject_year,
	entry.layout_orientation,
	entry.format_label,
	entry.is_active,
	entry.created_at,
	entry.updated_at,
	asset.name AS media_asset_name,
	asset.original_name,
	asset.preview_path,
	asset.stored_path,
	asset.content_type,
	asset.width,
	asset.height,
	asset.is_active AS media_asset_is_active,
	concat_ws(' ', entry.code, entry.name, entry.description, entry.category_code, asset.name) AS search_column
FROM public.media_bank_entries AS entry
JOIN public.media_assets AS asset
	ON asset.id = entry.media_asset_id;

WITH required(code, description) AS (
	VALUES
		('mediaBankEntry.create', 'Create photo-bank catalog entries'),
		('mediaBankEntry.list', 'List photo-bank catalog entries'),
		('mediaBankEntry.detail', 'View photo-bank catalog entry details and resolve by code'),
		('mediaBankEntry.update', 'Update photo-bank catalog entries'),
		('mediaBankEntry.delete', 'Delete photo-bank catalog entries')
)
INSERT INTO public.permissions(code, description)
SELECT code, description
FROM required
ON CONFLICT (code) DO UPDATE
SET description = EXCLUDED.description;

WITH required(permission_code) AS (
	VALUES
		('mediaBankEntry.create'),
		('mediaBankEntry.list'),
		('mediaBankEntry.detail'),
		('mediaBankEntry.update'),
		('mediaBankEntry.delete')
)
INSERT INTO public.role_permissions(role_id, permission_code)
SELECT 'admin', permission_code
FROM required
ON CONFLICT DO NOTHING;

GRANT SELECT, INSERT, UPDATE, DELETE
	ON TABLE public.media_bank_entries
	TO steklo;

GRANT SELECT
	ON TABLE public.media_bank_entries_list
	TO steklo;

COMMIT;
