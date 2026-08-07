BEGIN;

CREATE TABLE public.eurocode_glass_types (
	code text PRIMARY KEY,
	name text NOT NULL,
	product_kind_code text NOT NULL
		REFERENCES public.product_kinds(code),
	is_glass boolean NOT NULL,
	is_fitting boolean NOT NULL,
	sort_order integer NOT NULL,

	CONSTRAINT eurocode_glass_types_code_check CHECK (
		code = upper(code)
		AND code ~ '^[A-Z]$'
	),
	CONSTRAINT eurocode_glass_types_name_check CHECK (
		btrim(name) <> ''
	),
	CONSTRAINT eurocode_glass_types_kind_check CHECK (
		btrim(product_kind_code) <> ''
	),
	CONSTRAINT eurocode_glass_types_flags_check CHECK (
		is_glass <> is_fitting
	),
	CONSTRAINT eurocode_glass_types_sort_order_check CHECK (
		sort_order > 0
	),
	CONSTRAINT eurocode_glass_types_sort_order_key UNIQUE (sort_order)
);

INSERT INTO public.eurocode_glass_types (
	code,
	name,
	product_kind_code,
	is_glass,
	is_fitting,
	sort_order
)
VALUES
	('A', 'Ветровое стекло', 'windshield', true, false, 10),
	('B', 'Заднее стекло', 'rear_glass', true, false, 20),
	('C', 'Ветровое стекло под панораму', 'windshield', true, false, 30),
	('D', 'Фурнитура к ветровому стеклу', 'moulding', false, true, 40),
	('E', 'Фурнитура к заднему стеклу', 'moulding', false, true, 50),
	('F', 'Плоское боковое стекло', 'side_glass', true, false, 60),
	('G', 'Стекло крыши, люка или перегородки', 'other', true, false, 70),
	('H', 'Фурнитура к плоскому кузовному стеклу', 'moulding', false, true, 80),
	('L', 'Левое боковое стекло', 'side_glass', true, false, 90),
	('M', 'Фурнитура к левому боковому стеклу', 'moulding', false, true, 100),
	('R', 'Правое боковое стекло', 'side_glass', true, false, 110),
	('T', 'Фурнитура к правому боковому стеклу', 'moulding', false, true, 120)
ON CONFLICT (code) DO UPDATE
SET
	name = EXCLUDED.name,
	product_kind_code = EXCLUDED.product_kind_code,
	is_glass = EXCLUDED.is_glass,
	is_fitting = EXCLUDED.is_fitting,
	sort_order = EXCLUDED.sort_order;

ALTER TABLE public.products
	ADD COLUMN eurocode_glass_type_code text
		REFERENCES public.eurocode_glass_types(code);

UPDATE public.products AS product
SET eurocode_glass_type_code = upper(substr(btrim(product.eurocode), 5, 1))
WHERE product.eurocode IS NOT NULL
	AND length(btrim(product.eurocode)) >= 5
	AND EXISTS (
		SELECT 1
		FROM public.eurocode_glass_types AS glass_type
		WHERE glass_type.code = upper(substr(btrim(product.eurocode), 5, 1))
	);

CREATE INDEX products_eurocode_glass_type_code_idx
	ON public.products (eurocode_glass_type_code);

ALTER TABLE public.product_field_overrides
	DROP CONSTRAINT product_field_overrides_field_name_check;

ALTER TABLE public.product_field_overrides
	ADD CONSTRAINT product_field_overrides_field_name_check
	CHECK (
		field_name IN (
			'product_class',
			'product_brand_id',
			'original_product_brand_id',
			'supplier_id',
			'description',
			'product_kind_id',
			'eurocode_glass_type_code',
			'glass_manufacturing_type_code',
			'glass_mount_type_code',
			'product_width',
			'product_height',
			'product_weight',
			'vehicle_steering_position_code',
			'glass_property',
			'glass_color_code',
			'sun_strip_color_code',
			'source_tech_data',
			'source_features',
			'eurocode_features',
			'glass_change_code',
			'sens_camera_window'
		)
	);

INSERT INTO public.permissions (
	code,
	description
)
VALUES
	('eurocodeGlassType.create', 'Create Eurocode glass types'),
	('eurocodeGlassType.list', 'List Eurocode glass types'),
	('eurocodeGlassType.detail', 'View a Eurocode glass type'),
	('eurocodeGlassType.update', 'Update a Eurocode glass type'),
	('eurocodeGlassType.delete', 'Delete a Eurocode glass type')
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
	'eurocodeGlassType.create',
	'eurocodeGlassType.list',
	'eurocodeGlassType.detail',
	'eurocodeGlassType.update',
	'eurocodeGlassType.delete'
)
ON CONFLICT DO NOTHING;

COMMIT;
