BEGIN;

-- Restore the catalogue default introduced by migration 000119.
UPDATE public.vehicle_group_glass_summary_columns
SET is_conditionable = false
WHERE code = 'product_class';

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'vehicleGroupGlass.summary',
	'vehicleGroupGlass.summaryConditions',
	'vehicleGroupGlass.removeSummaryClass'
);

DELETE FROM public.permissions
WHERE code IN (
	'vehicleGroupGlass.summary',
	'vehicleGroupGlass.summaryConditions',
	'vehicleGroupGlass.removeSummaryClass'
);

DROP TRIGGER IF EXISTS vehicle_group_glass_summary_column_condition_cleanup
	ON public.vehicle_group_glass_summary_columns;
DROP FUNCTION IF EXISTS public.vehicle_group_glass_summary_column_condition_cleanup();

DROP TRIGGER IF EXISTS vehicle_group_variant_glass_summary_condition_validate
	ON public.vehicle_group_variant_glass_summary_conditions;
DROP FUNCTION IF EXISTS public.vehicle_group_variant_glass_summary_condition_validate();
DROP TABLE IF EXISTS public.vehicle_group_variant_glass_summary_conditions;

DROP TRIGGER IF EXISTS product_vehicle_group_body_validate
	ON public.product_vehicle_group_bodies;
DROP FUNCTION IF EXISTS public.product_vehicle_group_body_validate();
DROP TABLE IF EXISTS public.product_vehicle_group_bodies;

DROP TRIGGER IF EXISTS product_vehicle_group_variant_validate
	ON public.product_vehicle_group_variants;
DROP FUNCTION IF EXISTS public.product_vehicle_group_variant_validate();
DROP TABLE IF EXISTS public.product_vehicle_group_variants;

COMMIT;
