BEGIN;

DO $$
BEGIN
	CREATE TYPE vehicle_generation_descr_type AS ENUM ('code', 'num');
EXCEPTION WHEN duplicate_object THEN
	NULL;
END;
$$;

CREATE OR REPLACE FUNCTION int_to_roman(n int)
RETURNS text
LANGUAGE plpgsql
IMMUTABLE
STRICT
AS $$
DECLARE
	result text := '';
	vals int[] := ARRAY[1000,900,500,400,100,90,50,40,10,9,5,4,1];
	syms text[] := ARRAY['M','CM','D','CD','C','XC','L','XL','X','IX','V','IV','I'];
	i int;
	num int := n;
BEGIN
	IF n <= 0 THEN
		RETURN NULL;
	END IF;

	FOR i IN 1..array_length(vals, 1) LOOP
		WHILE num >= vals[i] LOOP
			result := result || syms[i];
			num := num - vals[i];
		END LOOP;
	END LOOP;

	RETURN result;
END;
$$;

DROP TABLE IF EXISTS public.vehicle_group_vehicles CASCADE;
DROP TABLE IF EXISTS public.vehicle_groups CASCADE;

CREATE TABLE public.vehicle_groups (
	id int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

	vehicle_model_id int NOT NULL REFERENCES public.vehicle_models(id),

	generation_num int,
	generation_num_roman text GENERATED ALWAYS AS (int_to_roman(generation_num)) STORED,
	generation_code text,
	generation_descr_type vehicle_generation_descr_type NOT NULL DEFAULT 'code',

	eurocode text,
	article_num text NOT NULL UNIQUE,

	is_active boolean NOT NULL DEFAULT true,

	name_cache text NOT NULL DEFAULT '',
	marketplace_fields jsonb NOT NULL DEFAULT '{}'::jsonb,

	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),

	CONSTRAINT vehicle_groups_generation_check CHECK (
		generation_num IS NOT NULL OR generation_code IS NOT NULL
	),
	CONSTRAINT vehicle_groups_marketplace_fields_object_check CHECK (
		jsonb_typeof(marketplace_fields) = 'object'
	)
);

CREATE INDEX vehicle_groups_vehicle_model_id_idx
	ON public.vehicle_groups(vehicle_model_id);

CREATE INDEX vehicle_groups_article_num_idx
	ON public.vehicle_groups(article_num);

DO $$
BEGIN
	IF to_regclass('public.product_vehicle_groups') IS NOT NULL THEN
		ALTER TABLE public.product_vehicle_groups
			DROP CONSTRAINT IF EXISTS product_vehicle_groups_vehicle_group_id_fkey;

		ALTER TABLE public.product_vehicle_groups
			ADD CONSTRAINT product_vehicle_groups_vehicle_group_id_fkey
			FOREIGN KEY (vehicle_group_id)
			REFERENCES public.vehicle_groups(id) ON DELETE CASCADE;
	END IF;
END;
$$;

COMMIT;
