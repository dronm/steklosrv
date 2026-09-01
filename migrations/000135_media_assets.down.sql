BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code LIKE 'mediaAsset.%'
	OR permission_code LIKE 'mediaSet.%'
	OR permission_code LIKE 'mediaSetItem.%';

DELETE FROM public.permissions
WHERE code LIKE 'mediaAsset.%'
	OR code LIKE 'mediaSet.%'
	OR code LIKE 'mediaSetItem.%';

DROP TABLE IF EXISTS public.media_set_items;
DROP TABLE IF EXISTS public.media_sets;
DROP TABLE IF EXISTS public.media_assets;

CREATE TABLE public.product_images (
	id text PRIMARY KEY,
	product_id integer NOT NULL REFERENCES public.products(id) ON DELETE CASCADE,
	sort_order integer NOT NULL,
	original_name text NOT NULL DEFAULT '',
	stored_path text NOT NULL,
	preview_path text,
	content_type text NOT NULL,
	size_bytes bigint NOT NULL,
	width integer,
	height integer,
	metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
	created_at timestamp without time zone NOT NULL DEFAULT now(),
	updated_at timestamp without time zone NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX product_images_product_sort_order_idx
	ON public.product_images(product_id, sort_order);

CREATE INDEX product_images_product_id_idx
	ON public.product_images(product_id);

CREATE INDEX product_images_metadata_idx
	ON public.product_images USING gin(metadata);

WITH required(code, description) AS (
	VALUES
		('productImage.list', 'List product images'),
		('productImage.upload', 'Upload product image'),
		('productImage.uploadUrl', 'Upload product image from URL'),
		('productImage.create', 'Create product image'),
		('productImage.delete', 'Delete product image'),
		('productImage.order', 'Change product image order'),
		('productImage.removeWatermarks', 'Remove image watermarks')
)
INSERT INTO public.permissions(code, description)
SELECT code, description
FROM required
ON CONFLICT (code) DO UPDATE
SET description = EXCLUDED.description;

WITH required(permission_code) AS (
	VALUES
		('productImage.list'),
		('productImage.upload'),
		('productImage.uploadUrl'),
		('productImage.create'),
		('productImage.delete'),
		('productImage.order'),
		('productImage.removeWatermarks')
)
INSERT INTO public.role_permissions(role_id, permission_code)
SELECT 'admin', permission_code
FROM required
ON CONFLICT DO NOTHING;

COMMIT;
