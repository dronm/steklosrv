BEGIN;

ALTER TABLE public.product_classes
	ADD COLUMN summary_sort_order integer NOT NULL DEFAULT 1000;

ALTER TABLE public.product_classes
	ADD CONSTRAINT product_classes_summary_sort_order_check CHECK (summary_sort_order > 0);

UPDATE public.product_classes
SET summary_sort_order = CASE code
	WHEN 'OEM' THEN 10
	WHEN 'ARG' THEN 20
	WHEN 'OM' THEN 30
	WHEN 'ANL' THEN 40
	ELSE summary_sort_order
END
WHERE code IN ('OEM', 'ARG', 'OM', 'ANL');

ALTER TABLE public.sun_strip_colors
	ADD COLUMN name_short text;

UPDATE public.sun_strip_colors
SET name_short = name;

UPDATE public.sun_strip_colors
SET name_short = CASE code
	WHEN 'BL' THEN 'голубая'
	WHEN 'GN' THEN 'зелёная'
	WHEN 'GY' THEN 'серая'
	ELSE name_short
END;

ALTER TABLE public.sun_strip_colors
	ALTER COLUMN name_short SET NOT NULL;

ALTER TABLE public.sun_strip_colors
	ADD CONSTRAINT sun_strip_colors_name_short_check CHECK (btrim(name_short) <> '');

CREATE TABLE public.vehicle_group_glass_summary_columns (
	code text PRIMARY KEY,
	label text NOT NULL,
	sort_order integer NOT NULL,
	is_conditionable boolean NOT NULL DEFAULT true,

	CONSTRAINT vehicle_group_glass_summary_columns_code_check CHECK (btrim(code) <> ''),
	CONSTRAINT vehicle_group_glass_summary_columns_label_check CHECK (btrim(label) <> ''),
	CONSTRAINT vehicle_group_glass_summary_columns_sort_order_check CHECK (sort_order > 0),
	CONSTRAINT vehicle_group_glass_summary_columns_sort_order_key UNIQUE (sort_order)
);

INSERT INTO public.vehicle_group_glass_summary_columns (
	code,
	label,
	sort_order,
	is_conditionable
)
VALUES
	('product_class', 'ОТК', 10, false),
	('eurocode', 'еврокод', 20, true),
	('acoustic', 'акустик', 30, true),
	('protection', 'защита', 40, true),
	('projection', 'проекция', 50, true),
	('sun_strip', 'полоса', 60, true),
	('steering', 'руль', 70, true),
	('rain_light_sensor', 'ДД', 80, true),
	('humidity_sensor', 'ДЗ', 90, true),
	('camera_count', 'камера', 100, true),
	('camera_heat', 'ОК', 110, true),
	('wiper_heat', 'ОЩ', 120, true),
	('full_heat', 'ПО', 130, true),
	('antennas', 'антенны', 140, true),
	('brand', 'бренд', 150, true),
	('article_num', 'артикул', 160, true)
ON CONFLICT (code) DO UPDATE
SET
	label = EXCLUDED.label,
	sort_order = EXCLUDED.sort_order,
	is_conditionable = EXCLUDED.is_conditionable;

INSERT INTO public.permissions (
	code,
	description
)
VALUES
	('vehicleGroupGlassSummaryColumn.create', 'Create vehicle-group glass summary columns'),
	('vehicleGroupGlassSummaryColumn.list', 'List vehicle-group glass summary columns'),
	('vehicleGroupGlassSummaryColumn.detail', 'View a vehicle-group glass summary column'),
	('vehicleGroupGlassSummaryColumn.update', 'Update a vehicle-group glass summary column'),
	('vehicleGroupGlassSummaryColumn.delete', 'Delete a vehicle-group glass summary column')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.role_permissions (
	role_id,
	permission_code
)
SELECT
	'admin',
	permission.code
FROM public.permissions AS permission
WHERE permission.code IN (
	'vehicleGroupGlassSummaryColumn.create',
	'vehicleGroupGlassSummaryColumn.list',
	'vehicleGroupGlassSummaryColumn.detail',
	'vehicleGroupGlassSummaryColumn.update',
	'vehicleGroupGlassSummaryColumn.delete'
)
ON CONFLICT DO NOTHING;

COMMIT;
