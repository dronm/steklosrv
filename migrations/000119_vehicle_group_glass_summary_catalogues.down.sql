BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'vehicleGroupGlassSummaryColumn.create',
	'vehicleGroupGlassSummaryColumn.list',
	'vehicleGroupGlassSummaryColumn.detail',
	'vehicleGroupGlassSummaryColumn.update',
	'vehicleGroupGlassSummaryColumn.delete'
);

DELETE FROM public.permissions
WHERE code IN (
	'vehicleGroupGlassSummaryColumn.create',
	'vehicleGroupGlassSummaryColumn.list',
	'vehicleGroupGlassSummaryColumn.detail',
	'vehicleGroupGlassSummaryColumn.update',
	'vehicleGroupGlassSummaryColumn.delete'
);

DROP TABLE IF EXISTS public.vehicle_group_glass_summary_columns;

ALTER TABLE public.sun_strip_colors
	DROP CONSTRAINT IF EXISTS sun_strip_colors_name_short_check;

ALTER TABLE public.sun_strip_colors
	DROP COLUMN IF EXISTS name_short;

ALTER TABLE public.product_classes
	DROP CONSTRAINT IF EXISTS product_classes_summary_sort_order_check;

ALTER TABLE public.product_classes
	DROP COLUMN IF EXISTS summary_sort_order;

COMMIT;
