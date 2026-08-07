BEGIN;

CREATE TABLE IF NOT EXISTS public.product_images (
	id text PRIMARY KEY,
	product_id integer NOT NULL REFERENCES public.products (id) ON DELETE CASCADE,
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

CREATE UNIQUE INDEX IF NOT EXISTS product_images_product_sort_order_idx
	ON public.product_images USING btree (product_id, sort_order);

CREATE INDEX IF NOT EXISTS product_images_product_id_idx
	ON public.product_images USING btree (product_id);

CREATE INDEX IF NOT EXISTS product_images_metadata_idx
	ON public.product_images USING gin (metadata);

COMMIT;
