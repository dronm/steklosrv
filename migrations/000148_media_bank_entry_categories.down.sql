BEGIN;
ALTER TABLE public.media_bank_entries ADD COLUMN category_code text;
UPDATE public.media_bank_entries AS entry SET category_code = category.code
FROM public.media_bank_entry_categories AS category WHERE category.id = entry.media_bank_entry_category_id;
ALTER TABLE public.media_bank_entries ALTER COLUMN category_code SET NOT NULL;
ALTER TABLE public.media_bank_entries ADD CONSTRAINT media_bank_entries_category_code_check CHECK (category_code ~ '^[a-z][a-z0-9_]*$');
DROP VIEW public.media_bank_entries_list;
DROP INDEX public.media_bank_entries_category_idx;
ALTER TABLE public.media_bank_entries DROP COLUMN media_bank_entry_category_id;
CREATE INDEX media_bank_entries_category_idx ON public.media_bank_entries(category_code, is_active, code);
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


GRANT SELECT ON public.media_bank_entries_list TO steklo;
DELETE FROM public.role_permissions WHERE permission_code LIKE 'mediaBankEntryCategory.%';
DELETE FROM public.permissions WHERE code LIKE 'mediaBankEntryCategory.%';
DROP TABLE public.media_bank_entry_categories;
COMMIT;
