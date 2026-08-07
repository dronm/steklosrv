BEGIN;

-- Every workbook summary column can be selected and can own a footer condition.
UPDATE public.vehicle_group_glass_summary_columns
SET is_conditionable = true
WHERE NOT is_conditionable;

CREATE TABLE public.product_vehicle_group_variants (
	product_vehicle_group_id integer NOT NULL
		REFERENCES public.product_vehicle_groups(id) ON DELETE CASCADE,
	vehicle_group_variant_id integer NOT NULL
		REFERENCES public.vehicle_group_variants(id)
		ON DELETE CASCADE DEFERRABLE INITIALLY DEFERRED,
	PRIMARY KEY (
		product_vehicle_group_id,
		vehicle_group_variant_id
	)
);

CREATE INDEX product_vehicle_group_variants_variant_idx
	ON public.product_vehicle_group_variants (
		vehicle_group_variant_id,
		product_vehicle_group_id
	);

CREATE TABLE public.product_vehicle_group_bodies (
	product_vehicle_group_id integer NOT NULL
		REFERENCES public.product_vehicle_groups(id) ON DELETE CASCADE,
	vehicle_group_body_id integer NOT NULL
		REFERENCES public.vehicle_group_bodies(id)
		ON DELETE CASCADE DEFERRABLE INITIALLY DEFERRED,
	PRIMARY KEY (
		product_vehicle_group_id,
		vehicle_group_body_id
	)
);

CREATE INDEX product_vehicle_group_bodies_body_idx
	ON public.product_vehicle_group_bodies (
		vehicle_group_body_id,
		product_vehicle_group_id
	);

CREATE OR REPLACE FUNCTION public.product_vehicle_group_variant_validate()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
	IF NOT EXISTS (
		SELECT 1
		FROM public.product_vehicle_groups AS binding
		JOIN public.vehicle_group_variants AS variant
			ON variant.id = NEW.vehicle_group_variant_id
		WHERE binding.id = NEW.product_vehicle_group_id
			AND binding.vehicle_group_id = variant.vehicle_group_id
	) THEN
		RAISE EXCEPTION
			'vehicle group variant % does not belong to product binding % vehicle group',
			NEW.vehicle_group_variant_id,
			NEW.product_vehicle_group_id
			USING ERRCODE = '23514';
	END IF;

	RETURN NEW;
END;
$$;

CREATE TRIGGER product_vehicle_group_variant_validate
BEFORE INSERT OR UPDATE
ON public.product_vehicle_group_variants
FOR EACH ROW
EXECUTE FUNCTION public.product_vehicle_group_variant_validate();

CREATE OR REPLACE FUNCTION public.product_vehicle_group_body_validate()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
	IF NOT EXISTS (
		SELECT 1
		FROM public.product_vehicle_groups AS binding
		JOIN public.vehicle_group_bodies AS body
			ON body.id = NEW.vehicle_group_body_id
		JOIN public.vehicle_group_variants AS variant
			ON variant.id = body.vehicle_group_variant_id
		WHERE binding.id = NEW.product_vehicle_group_id
			AND binding.vehicle_group_id = variant.vehicle_group_id
	) THEN
		RAISE EXCEPTION
			'vehicle group body % does not belong to product binding % vehicle group',
			NEW.vehicle_group_body_id,
			NEW.product_vehicle_group_id
			USING ERRCODE = '23514';
	END IF;

	RETURN NEW;
END;
$$;

CREATE TRIGGER product_vehicle_group_body_validate
BEFORE INSERT OR UPDATE
ON public.product_vehicle_group_bodies
FOR EACH ROW
EXECUTE FUNCTION public.product_vehicle_group_body_validate();

-- Backfill the current effective applicability from immutable distribution
-- snapshots. New distributions keep both representations in sync.
INSERT INTO public.product_vehicle_group_variants (
	product_vehicle_group_id,
	vehicle_group_variant_id
)
SELECT
	binding.id,
	distribution_variant.vehicle_group_variant_id
FROM public.product_vehicle_groups AS binding
JOIN public.vehicle_group_product_distribution_variants AS distribution_variant
	ON distribution_variant.distribution_id = binding.distribution_id
ON CONFLICT DO NOTHING;

INSERT INTO public.product_vehicle_group_bodies (
	product_vehicle_group_id,
	vehicle_group_body_id
)
SELECT
	binding.id,
	distribution_body.vehicle_group_body_id
FROM public.product_vehicle_groups AS binding
JOIN public.vehicle_group_product_distribution_bodies AS distribution_body
	ON distribution_body.distribution_id = binding.distribution_id
ON CONFLICT DO NOTHING;

CREATE TABLE public.vehicle_group_variant_glass_summary_conditions (
	vehicle_group_variant_id integer NOT NULL
		REFERENCES public.vehicle_group_variants(id) ON DELETE CASCADE,
	column_code text NOT NULL
		REFERENCES public.vehicle_group_glass_summary_columns(code)
		ON UPDATE CASCADE ON DELETE CASCADE,
	condition_text text NOT NULL DEFAULT '',
	created_by integer REFERENCES public.users(id) ON DELETE SET NULL,
	updated_by integer REFERENCES public.users(id) ON DELETE SET NULL,
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),
	PRIMARY KEY (
		vehicle_group_variant_id,
		column_code
	)
);

CREATE INDEX vehicle_group_variant_glass_summary_conditions_column_idx
	ON public.vehicle_group_variant_glass_summary_conditions (
		column_code,
		vehicle_group_variant_id
	);

CREATE OR REPLACE FUNCTION public.vehicle_group_variant_glass_summary_condition_validate()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
	IF NOT EXISTS (
		SELECT 1
		FROM public.vehicle_group_glass_summary_columns AS summary_column
		WHERE summary_column.code = NEW.column_code
			AND summary_column.is_conditionable
	) THEN
		RAISE EXCEPTION
			'vehicle group glass summary column % cannot have a condition',
			NEW.column_code
			USING ERRCODE = '23514';
	END IF;

	NEW.condition_text := btrim(NEW.condition_text);
	NEW.updated_at := now();
	RETURN NEW;
END;
$$;

CREATE TRIGGER vehicle_group_variant_glass_summary_condition_validate
BEFORE INSERT OR UPDATE
ON public.vehicle_group_variant_glass_summary_conditions
FOR EACH ROW
EXECUTE FUNCTION public.vehicle_group_variant_glass_summary_condition_validate();

CREATE OR REPLACE FUNCTION public.vehicle_group_glass_summary_column_condition_cleanup()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
	IF OLD.is_conditionable AND NOT NEW.is_conditionable THEN
		DELETE FROM public.vehicle_group_variant_glass_summary_conditions
		WHERE column_code = NEW.code;
	END IF;

	RETURN NEW;
END;
$$;

CREATE TRIGGER vehicle_group_glass_summary_column_condition_cleanup
AFTER UPDATE OF is_conditionable
ON public.vehicle_group_glass_summary_columns
FOR EACH ROW
EXECUTE FUNCTION public.vehicle_group_glass_summary_column_condition_cleanup();

INSERT INTO public.permissions (
	code,
	description
)
VALUES
	('vehicleGroupGlass.summary', 'View a subgroup distributed-glass summary'),
	('vehicleGroupGlass.summaryConditions', 'Change selected subgroup-summary columns and their conditions'),
	('vehicleGroupGlass.removeSummaryClass', 'Remove products of one class from a subgroup')
ON CONFLICT (code) DO UPDATE
SET description = EXCLUDED.description;

INSERT INTO public.role_permissions (
	role_id,
	permission_code
)
SELECT
	'admin',
	permission.code
FROM public.permissions AS permission
WHERE permission.code IN (
	'vehicleGroupGlass.summary',
	'vehicleGroupGlass.summaryConditions',
	'vehicleGroupGlass.removeSummaryClass'
)
ON CONFLICT DO NOTHING;

COMMIT;
