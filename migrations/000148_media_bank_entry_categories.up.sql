BEGIN;
CREATE TABLE public.media_bank_entry_categories (
	id serial PRIMARY KEY,
	code text NOT NULL UNIQUE CHECK (code ~ '^[a-z][a-z0-9_]*$'),
	name text NOT NULL CHECK (btrim(name) <> '' AND name = btrim(name))
);
INSERT INTO public.media_bank_entry_categories(code, name)
SELECT DISTINCT category_code, category_code FROM public.media_bank_entries ORDER BY category_code;
ALTER TABLE public.media_bank_entries ADD COLUMN media_bank_entry_category_id integer;
UPDATE public.media_bank_entries AS entry SET media_bank_entry_category_id = category.id
FROM public.media_bank_entry_categories AS category WHERE category.code = entry.category_code;
ALTER TABLE public.media_bank_entries ALTER COLUMN media_bank_entry_category_id SET NOT NULL;
ALTER TABLE public.media_bank_entries ADD CONSTRAINT media_bank_entries_category_fk
	FOREIGN KEY (media_bank_entry_category_id) REFERENCES public.media_bank_entry_categories(id) ON DELETE RESTRICT;
DROP VIEW public.media_bank_entries_list;
DROP INDEX public.media_bank_entries_category_idx;
ALTER TABLE public.media_bank_entries DROP COLUMN category_code;
CREATE INDEX media_bank_entries_category_idx ON public.media_bank_entries(media_bank_entry_category_id, is_active, code);
CREATE VIEW public.media_bank_entries_list AS
SELECT
	entry.code,
	entry.name,
	entry.description,
	category.code AS category_code,
	category.name AS category_name,
	entry.media_bank_entry_category_id,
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
	concat_ws(' ', entry.code, entry.name, entry.description, category.code, category.name, asset.name) AS search_column
FROM public.media_bank_entries AS entry
JOIN public.media_assets AS asset
	ON asset.id = entry.media_asset_id
JOIN public.media_bank_entry_categories AS category
	ON category.id = entry.media_bank_entry_category_id;


INSERT INTO public.permissions(code, description)
SELECT 'mediaBankEntryCategory.' || action, description
FROM (VALUES ('create', 'Создание категории фотобанка'), ('list', 'Список категорий фотобанка'),
	('detail', 'Просмотр категории фотобанка'), ('update', 'Изменение категории фотобанка'), ('delete', 'Удаление категории фотобанка')) AS required(action, description)
ON CONFLICT (code) DO UPDATE SET description = EXCLUDED.description;
INSERT INTO public.role_permissions(role_id, permission_code)
SELECT 'admin', code FROM public.permissions WHERE code LIKE 'mediaBankEntryCategory.%' ON CONFLICT DO NOTHING;
GRANT SELECT, INSERT, UPDATE, DELETE ON public.media_bank_entry_categories TO steklo;
GRANT USAGE, SELECT ON SEQUENCE public.media_bank_entry_categories_id_seq TO steklo;
GRANT SELECT ON public.media_bank_entries_list TO steklo;
COMMIT;
