BEGIN;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- catalogue groups
CREATE TABLE IF NOT EXISTS public.catalogue_groups (
	code text PRIMARY KEY,
	name text NOT NULL,
	description text,
	source_sheet text,
	source_range text,
	sort_order integer NOT NULL DEFAULT 100,
	is_active boolean NOT NULL DEFAULT true,
	created_at timestamp with time zone NOT NULL DEFAULT now(),
	updated_at timestamp with time zone NOT NULL DEFAULT now(),
	CONSTRAINT catalogue_groups_code_check CHECK (code ~ '^[a-z0-9_]+$')
);

COMMENT ON TABLE public.catalogue_groups IS 'Catalogue group registry extracted from the workbook dictionaries, mostly from БД, Цена and marketplace assembly sheets.';

-- catalogue_items
CREATE TABLE IF NOT EXISTS public.catalogue_items (
	group_code text NOT NULL,
	item_code text NOT NULL,
	parent_code text,
	name text NOT NULL,
	short_name text,
	description text,
	marketplace_label text,
	attrs jsonb NOT NULL DEFAULT '{}'::jsonb,
	sort_order integer NOT NULL DEFAULT 100,
	is_active boolean NOT NULL DEFAULT true,
	created_at timestamp with time zone NOT NULL DEFAULT now(),
	updated_at timestamp with time zone NOT NULL DEFAULT now(),
	PRIMARY KEY (group_code, item_code),
	CONSTRAINT catalogue_items_group_fk FOREIGN KEY (group_code)
		REFERENCES public.catalogue_groups(code) ON DELETE CASCADE,
	CONSTRAINT catalogue_items_parent_fk FOREIGN KEY (group_code, parent_code)
		REFERENCES public.catalogue_items(group_code, item_code) ON DELETE RESTRICT,
	CONSTRAINT catalogue_items_code_check CHECK (btrim(item_code) <> ''),
	CONSTRAINT catalogue_items_attrs_object_check CHECK (jsonb_typeof(attrs) = 'object')
);

CREATE INDEX IF NOT EXISTS catalogue_items_group_sort_idx
	ON public.catalogue_items (group_code, sort_order, item_code);
CREATE INDEX IF NOT EXISTS catalogue_items_attrs_gin_idx
	ON public.catalogue_items USING gin (attrs);
CREATE INDEX IF NOT EXISTS catalogue_items_name_trgm_idx
	ON public.catalogue_items USING gin (name gin_trgm_ops);

COMMENT ON TABLE public.catalogue_items IS 'Generic catalogue item values. Use group_code to distinguish glass colors, option codes, body types, notes, pricing modes and similar spreadsheet dictionaries.';

-- marketplaces
CREATE TABLE IF NOT EXISTS public.marketplaces (
	code text PRIMARY KEY,
	name text NOT NULL,
	description text,
	is_active boolean NOT NULL DEFAULT true,
	sort_order integer NOT NULL DEFAULT 100,
	created_at timestamp with time zone NOT NULL DEFAULT now(),
	updated_at timestamp with time zone NOT NULL DEFAULT now(),
	CONSTRAINT marketplaces_code_check CHECK (code ~ '^[a-z0-9_]+$')
);

CREATE TABLE IF NOT EXISTS public.marketplace_templates (
	code text PRIMARY KEY,
	marketplace_code text NOT NULL,
	name text NOT NULL,
	description text,
	title_template text NOT NULL DEFAULT '',
	description_template text NOT NULL DEFAULT '',
	attrs jsonb NOT NULL DEFAULT '{}'::jsonb,
	is_default boolean NOT NULL DEFAULT false,
	is_active boolean NOT NULL DEFAULT true,
	sort_order integer NOT NULL DEFAULT 100,
	created_at timestamp with time zone NOT NULL DEFAULT now(),
	updated_at timestamp with time zone NOT NULL DEFAULT now(),
	CONSTRAINT marketplace_templates_marketplace_fk FOREIGN KEY (marketplace_code)
		REFERENCES public.marketplaces(code) ON DELETE RESTRICT,
	CONSTRAINT marketplace_templates_attrs_object_check CHECK (jsonb_typeof(attrs) = 'object')
);

CREATE UNIQUE INDEX IF NOT EXISTS marketplace_templates_default_uidx
	ON public.marketplace_templates (marketplace_code)
	WHERE is_default;
CREATE INDEX IF NOT EXISTS marketplace_templates_marketplace_idx
	ON public.marketplace_templates (marketplace_code, sort_order);
CREATE INDEX IF NOT EXISTS marketplace_templates_attrs_gin_idx
	ON public.marketplace_templates USING gin (attrs);

CREATE TABLE IF NOT EXISTS public.text_blocks (
	code text PRIMARY KEY,
	marketplace_code text,
	placement_code text NOT NULL,
	name text NOT NULL,
	body text NOT NULL,
	attrs jsonb NOT NULL DEFAULT '{}'::jsonb,
	is_active boolean NOT NULL DEFAULT true,
	sort_order integer NOT NULL DEFAULT 100,
	created_at timestamp with time zone NOT NULL DEFAULT now(),
	updated_at timestamp with time zone NOT NULL DEFAULT now(),
	CONSTRAINT text_blocks_marketplace_fk FOREIGN KEY (marketplace_code)
		REFERENCES public.marketplaces(code) ON DELETE RESTRICT,
	CONSTRAINT text_blocks_attrs_object_check CHECK (jsonb_typeof(attrs) = 'object')
);

CREATE INDEX IF NOT EXISTS text_blocks_marketplace_placement_idx
	ON public.text_blocks (marketplace_code, placement_code, sort_order);
CREATE INDEX IF NOT EXISTS text_blocks_body_trgm_idx
	ON public.text_blocks USING gin (body gin_trgm_ops);
CREATE INDEX IF NOT EXISTS text_blocks_attrs_gin_idx
	ON public.text_blocks USING gin (attrs);
COMMIT;
