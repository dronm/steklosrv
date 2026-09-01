BEGIN;

ALTER TABLE public.vehicle_group_variant_glass_summary_conditions
	RENAME TO vehicle_group_variant_glass_summary_annotations;

ALTER TABLE public.vehicle_group_variant_glass_summary_annotations
	RENAME CONSTRAINT vehicle_group_variant_glass_summary_conditions_pkey
	TO vehicle_group_variant_glass_summary_annotations_pkey;

ALTER INDEX public.vehicle_group_variant_glass_summary_conditions_column_idx
	RENAME TO vehicle_group_variant_glass_summary_annotations_column_idx;

ALTER TRIGGER vehicle_group_variant_glass_summary_condition_validate
	ON public.vehicle_group_variant_glass_summary_annotations
	RENAME TO vehicle_group_variant_glass_summary_annotation_validate;

ALTER FUNCTION public.vehicle_group_variant_glass_summary_condition_validate()
	RENAME TO vehicle_group_variant_glass_summary_annotation_validate;

ALTER TRIGGER vehicle_group_glass_summary_column_condition_cleanup
	ON public.vehicle_group_glass_summary_columns
	RENAME TO vehicle_group_glass_summary_column_annotation_cleanup;

ALTER FUNCTION public.vehicle_group_glass_summary_column_condition_cleanup()
	RENAME TO vehicle_group_glass_summary_column_annotation_cleanup;

ALTER TABLE public.vehicle_group_variant_glass_summary_annotations
	ALTER COLUMN condition_text DROP DEFAULT,
	ALTER COLUMN condition_text DROP NOT NULL,
	ADD COLUMN differences_text text,
	ADD COLUMN features_text text;

CREATE OR REPLACE FUNCTION public.vehicle_group_variant_glass_summary_annotation_validate()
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
			'vehicle group glass summary column % cannot have annotations',
			NEW.column_code
			USING ERRCODE = '23514';
	END IF;

	NEW.condition_text := NULLIF(btrim(COALESCE(NEW.condition_text, '')), '');
	NEW.differences_text := NULLIF(btrim(COALESCE(NEW.differences_text, '')), '');
	NEW.features_text := NULLIF(btrim(COALESCE(NEW.features_text, '')), '');
	NEW.updated_at := now();
	RETURN NEW;
END;
$$;

CREATE OR REPLACE FUNCTION public.vehicle_group_glass_summary_column_annotation_cleanup()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
	IF OLD.is_conditionable AND NOT NEW.is_conditionable THEN
		DELETE FROM public.vehicle_group_variant_glass_summary_annotations
		WHERE column_code = NEW.code;
	END IF;

	RETURN NEW;
END;
$$;

INSERT INTO public.permissions (
	code,
	description
)
VALUES (
	'vehicleGroupGlass.summaryAnnotations',
	'Change selected subgroup-summary columns and their annotations'
)
ON CONFLICT (code) DO UPDATE
SET description = EXCLUDED.description;

INSERT INTO public.role_permissions (
	role_id,
	permission_code
)
SELECT
	role_permission.role_id,
	'vehicleGroupGlass.summaryAnnotations'
FROM public.role_permissions AS role_permission
WHERE role_permission.permission_code = 'vehicleGroupGlass.summaryConditions'
ON CONFLICT DO NOTHING;

DELETE FROM public.role_permissions
WHERE permission_code = 'vehicleGroupGlass.summaryConditions';

DELETE FROM public.permissions
WHERE code = 'vehicleGroupGlass.summaryConditions';

COMMIT;
