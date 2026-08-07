BEGIN;

CREATE TABLE public.vehicle_group_variants (
	id int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

	vehicle_group_id int NOT NULL REFERENCES public.vehicle_groups(id) ON DELETE CASCADE,

	article_num text NOT NULL UNIQUE,

	is_base boolean NOT NULL DEFAULT false,

	year_from int NOT NULL,
	year_to int,

	year_range int4range GENERATED ALWAYS AS (
		int4range(year_from, COALESCE(year_to, 9999) + 1, '[)')
	) STORED,

	region_code text,
	region_group_code text GENERATED ALWAYS AS (
		CASE
			WHEN region_code IS NULL THEN NULL
			ELSE 'vehicle_region'::text
		END
	) STORED,

	restyling_num int NOT NULL DEFAULT 0,

	name_cache text NOT NULL DEFAULT '',

	is_active boolean NOT NULL DEFAULT true,

	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),

	CONSTRAINT vehicle_group_variants_region_fk FOREIGN KEY (region_group_code, region_code)
		REFERENCES public.catalogue_items(group_code, item_code) ON DELETE RESTRICT,

	CONSTRAINT vehicle_group_variants_year_check CHECK (
		year_to IS NULL OR year_to >= year_from
	),

	CONSTRAINT vehicle_group_variants_restyling_check CHECK (
		restyling_num >= 0
	)
);

CREATE UNIQUE INDEX vehicle_group_variants_one_base_idx
	ON public.vehicle_group_variants(vehicle_group_id)
	WHERE is_base;

CREATE INDEX vehicle_group_variants_vehicle_group_id_idx
	ON public.vehicle_group_variants(vehicle_group_id);

CREATE INDEX vehicle_group_variants_article_num_idx
	ON public.vehicle_group_variants(article_num);

CREATE INDEX vehicle_group_variants_year_range_idx
	ON public.vehicle_group_variants USING gist(year_range);

CREATE INDEX vehicle_group_variants_region_code_idx
	ON public.vehicle_group_variants(region_code);

COMMIT;
