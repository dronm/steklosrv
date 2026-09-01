BEGIN;

INSERT INTO public.permissions (
	code,
	description
)
VALUES (
	'vehicleGroupGlass.summaryConditions',
	'Change selected subgroup-summary columns and their conditions'
)
ON CONFLICT (code) DO UPDATE
SET description = EXCLUDED.description;

INSERT INTO public.role_permissions (
	role_id,
	permission_code
)
SELECT
	role_permission.role_id,
	'vehicleGroupGlass.summaryConditions'
FROM public.role_permissions AS role_permission
WHERE role_permission.permission_code = 'vehicleGroupGlass.summaryAnnotations'
ON CONFLICT DO NOTHING;

DELETE FROM public.role_permissions
WHERE permission_code = 'vehicleGroupGlass.summaryAnnotations';

DELETE FROM public.permissions
WHERE code = 'vehicleGroupGlass.summaryAnnotations';

UPDATE public.vehicle_group_variant_glass_summary_annotations
SET condition_text = ''
WHERE condition_text IS NULL;

ALTER TABLE public.vehicle_group_variant_glass_summary_annotations
	DROP COLUMN features_text,
	DROP COLUMN differences_text,
	ALTER COLUMN condition_text SET DEFAULT '',
	ALTER COLUMN condition_text SET NOT NULL;

ALTER TRIGGER vehicle_group_variant_glass_summary_annotation_validate
	ON public.vehicle_group_variant_glass_summary_annotations
	RENAME TO vehicle_group_variant_glass_summary_condition_validate;

ALTER FUNCTION public.vehicle_group_variant_glass_summary_annotation_validate()
	RENAME TO vehicle_group_variant_glass_summary_condition_validate;

ALTER TABLE public.vehicle_group_variant_glass_summary_annotations
	RENAME CONSTRAINT vehicle_group_variant_glass_summary_annotations_pkey
	TO vehicle_group_variant_glass_summary_conditions_pkey;

ALTER INDEX public.vehicle_group_variant_glass_summary_annotations_column_idx
	RENAME TO vehicle_group_variant_glass_summary_conditions_column_idx;

ALTER TABLE public.vehicle_group_variant_glass_summary_annotations
	RENAME TO vehicle_group_variant_glass_summary_conditions;

ALTER TRIGGER vehicle_group_glass_summary_column_annotation_cleanup
	ON public.vehicle_group_glass_summary_columns
	RENAME TO vehicle_group_glass_summary_column_condition_cleanup;

ALTER FUNCTION public.vehicle_group_glass_summary_column_annotation_cleanup()
	RENAME TO vehicle_group_glass_summary_column_condition_cleanup;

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

COMMIT;
