BEGIN;

CREATE TABLE IF NOT EXISTS public.popularity_types
(
    id serial,
    code integer NOT NULL,
    name text COLLATE pg_catalog."default" NOT NULL,
    item_count integer,
    CONSTRAINT popularity_types_pkey PRIMARY KEY (id)
);

-- vehicle_types
CREATE TABLE IF NOT EXISTS public.vehicle_types
(
    id serial,
    name text COLLATE pg_catalog."default" NOT NULL,
    code integer NOT NULL DEFAULT 0,
    CONSTRAINT vehicle_types_pkey PRIMARY KEY (id)
);
CREATE UNIQUE INDEX IF NOT EXISTS vehicle_types_name_idx
    ON public.vehicle_types USING btree
    (lower(name) COLLATE pg_catalog."default" ASC NULLS LAST);

-- brands
CREATE TABLE IF NOT EXISTS public.vehicle_brands
(
    id serial,
    name text COLLATE pg_catalog."default" NOT NULL,
    name_variants text COLLATE pg_catalog."default",
    popularity_type_id integer,
	country_code text,
	is_active boolean NOT NULL DEFAULT true,
	created_at timestamp with time zone NOT NULL DEFAULT now(),
	updated_at timestamp with time zone NOT NULL DEFAULT now(),
	search_column tsvector GENERATED ALWAYS AS (
		to_tsvector('simple', coalesce(name, '') || ' ' || coalesce(name_variants, ''))
	) STORED,
    CONSTRAINT vehicle_brands_pkey PRIMARY KEY (id),
    CONSTRAINT vehicle_brands_popularity_type_id_fkey FOREIGN KEY (popularity_type_id)
        REFERENCES public.popularity_types (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
);
CREATE UNIQUE INDEX IF NOT EXISTS vehicle_brands_name_en_uidx
	ON public.vehicle_brands (lower(name));
CREATE INDEX IF NOT EXISTS vehicle_brands_search_idx
	ON public.vehicle_brands USING gin (search_column);

-- vehicle models
CREATE TABLE IF NOT EXISTS public.vehicle_models
(
    id serial,
    vehicle_brand_id integer,
    name text COLLATE pg_catalog."default" NOT NULL,
    name_variants text COLLATE pg_catalog."default",
    popularity_type_id integer,
    vehicle_type_id integer,
	is_active boolean NOT NULL DEFAULT true,
	created_at timestamp with time zone NOT NULL DEFAULT now(),
	updated_at timestamp with time zone NOT NULL DEFAULT now(),
	search_column tsvector GENERATED ALWAYS AS (
		to_tsvector('simple', coalesce(name, '') || ' ' || coalesce(name_variants, ''))
	) STORED,
    CONSTRAINT vehicle_models_pkey PRIMARY KEY (id),
    CONSTRAINT vehicle_models_vehicle_brand_id_fkey FOREIGN KEY (vehicle_brand_id)
        REFERENCES public.vehicle_brands (id) MATCH SIMPLE
        ON DELETE CASCADE,
    CONSTRAINT vehicle_models_popularity_type_id_fkey FOREIGN KEY (popularity_type_id)
        REFERENCES public.popularity_types (id) MATCH SIMPLE
        ON DELETE NO ACTION,
    CONSTRAINT vehicle_models_vehicle_type_id_fkey FOREIGN KEY (vehicle_type_id)
        REFERENCES public.vehicle_types (id) MATCH SIMPLE
        ON DELETE NO ACTION
);

CREATE UNIQUE INDEX IF NOT EXISTS vehicle_models_name_idx
    ON public.vehicle_models USING btree
    (vehicle_brand_id ASC NULLS LAST, lower(name) COLLATE pg_catalog."default" ASC NULLS LAST);
CREATE INDEX IF NOT EXISTS vehicle_models_search_idx
	ON public.vehicle_models USING gin (search_column);

-- body types
CREATE TABLE IF NOT EXISTS public.vehicle_body_types
(
    id serial,
    name text COLLATE pg_catalog."default" NOT NULL,
    name_full text COLLATE pg_catalog."default",
	is_active boolean NOT NULL DEFAULT true,
	created_at timestamp with time zone NOT NULL DEFAULT now(),
	updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT vehicle_body_types_pkey PRIMARY KEY (id)
);
CREATE UNIQUE INDEX IF NOT EXISTS vehicle_body_types_name_idx
    ON public.vehicle_body_types USING btree
    (lower(name) COLLATE pg_catalog."default" ASC NULLS LAST);

-- vehicle_body_doors
CREATE TABLE IF NOT EXISTS public.vehicle_body_doors
(
    id serial,
    name text COLLATE pg_catalog."default" NOT NULL,
    name_full text COLLATE pg_catalog."default",
    CONSTRAINT vehicle_body_doors_pkey PRIMARY KEY (id)
);
CREATE UNIQUE INDEX IF NOT EXISTS vehicle_body_doors_name_idx
    ON public.vehicle_body_doors USING btree
    (lower(name) COLLATE pg_catalog."default" ASC NULLS LAST);

-- vehicle_price_categories
CREATE TABLE IF NOT EXISTS public.vehicle_price_categories
(
    id serial,
    price_from numeric(15,2),
    price_to numeric(15,2),
    CONSTRAINT vehicle_price_categories_pkey PRIMARY KEY (id)
);
CREATE UNIQUE INDEX IF NOT EXISTS vehicle_price_categories_price_idx
    ON public.vehicle_price_categories USING btree
    (price_from ASC NULLS LAST, price_to ASC NULLS LAST);

-- vehicle_model_generations
CREATE TABLE IF NOT EXISTS public.vehicle_model_generations
(
    id serial,
    vehicle_model_id integer,
	generation_num text NOT NULL,
    year_from integer,
    year_to integer,
	restyling_code text,
	region_code text,
	display_name text,
	avito_title_name text,
	is_active boolean NOT NULL DEFAULT true,
	sort_order integer NOT NULL DEFAULT 100,
	created_at timestamp with time zone NOT NULL DEFAULT now(),
	updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT vehicle_model_generations_pkey PRIMARY KEY (id),
    CONSTRAINT vehicle_model_generations_vehicle_model_id_fkey FOREIGN KEY (vehicle_model_id)
        REFERENCES public.vehicle_models (id),
	CONSTRAINT vehicle_model_generations_year_from_check CHECK (year_from BETWEEN 1900 AND 2100),
	CONSTRAINT vehicle_model_generations_year_to_check CHECK (year_to IS NULL OR year_to BETWEEN 1900 AND 2100),
	CONSTRAINT vehicle_model_generations_year_range_check CHECK (year_to IS NULL OR year_to >= year_from)
);
CREATE INDEX IF NOT EXISTS vehicle_model_generations_idx
    ON public.vehicle_model_generations USING btree
    (vehicle_model_id ASC NULLS LAST, generation_num COLLATE pg_catalog."default" ASC NULLS LAST);

-- vehicle_bodies
CREATE TABLE IF NOT EXISTS public.vehicle_bodies
(
    id serial,
    name text COLLATE pg_catalog."default" NOT NULL,
    vehicle_body_type_id integer,
    year_from integer,
    year_to integer,
    vehicle_model_generation_id integer,
    model text COLLATE pg_catalog."default",
    vehicle_price_category_id integer,
    vehicle_body_door_id integer,
    vehicle_model_id integer,
    CONSTRAINT vehicle_bodies_pkey PRIMARY KEY (id),
    CONSTRAINT vehicle_bodies_vehicle_body_door_id_fkey FOREIGN KEY (vehicle_body_door_id)
        REFERENCES public.vehicle_body_doors (id),
    CONSTRAINT vehicle_bodies_vehicle_type_id_fkey FOREIGN KEY (vehicle_body_type_id)
        REFERENCES public.vehicle_body_types (id),
    CONSTRAINT vehicle_bodies_vehicle_model_generation_id_fkey FOREIGN KEY (vehicle_model_generation_id)
        REFERENCES public.vehicle_model_generations (id),
    CONSTRAINT vehicle_bodies_vehicle_model_id_fkey FOREIGN KEY (vehicle_model_id)
        REFERENCES public.vehicle_models (id),
    CONSTRAINT vehicle_bodies_vehicle_price_category_id_fkey FOREIGN KEY (vehicle_price_category_id)
        REFERENCES public.vehicle_price_categories (id)
);

COMMIT;
