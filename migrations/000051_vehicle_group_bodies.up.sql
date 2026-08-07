BEGIN;

CREATE TABLE public.vehicle_group_bodies (
	id int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

	vehicle_group_variant_id int NOT NULL
		REFERENCES public.vehicle_group_variants(id) ON DELETE CASCADE,

	body_type_id int NOT NULL REFERENCES public.vehicle_body_types(id),

	series_codes text[] NOT NULL DEFAULT '{}',
	index_codes text[] NOT NULL DEFAULT '{}',

	year_from int NOT NULL,
	year_to int,

	year_range int4range GENERATED ALWAYS AS (
		int4range(year_from, COALESCE(year_to, 9999) + 1, '[)')
	) STORED,

	name text,

	descr_cache text NOT NULL DEFAULT '',

	is_active boolean NOT NULL DEFAULT true,

	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),

	CONSTRAINT vehicle_group_bodies_year_check CHECK (
		year_to IS NULL OR year_to >= year_from
	)
);

CREATE INDEX vehicle_group_bodies_variant_id_idx
	ON public.vehicle_group_bodies(vehicle_group_variant_id);

CREATE INDEX vehicle_group_bodies_body_type_id_idx
	ON public.vehicle_group_bodies(body_type_id);

CREATE INDEX vehicle_group_bodies_year_range_idx
	ON public.vehicle_group_bodies USING gist(year_range);

CREATE INDEX vehicle_group_bodies_series_codes_idx
	ON public.vehicle_group_bodies USING gin(series_codes);

CREATE INDEX vehicle_group_bodies_index_codes_idx
	ON public.vehicle_group_bodies USING gin(index_codes);

COMMIT;
