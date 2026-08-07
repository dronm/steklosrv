BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'eurocodeGlassType.create',
	'eurocodeGlassType.list',
	'eurocodeGlassType.detail',
	'eurocodeGlassType.update',
	'eurocodeGlassType.delete'
);

DELETE FROM public.permissions
WHERE code IN (
	'eurocodeGlassType.create',
	'eurocodeGlassType.list',
	'eurocodeGlassType.detail',
	'eurocodeGlassType.update',
	'eurocodeGlassType.delete'
);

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

DROP INDEX IF EXISTS public.products_eurocode_glass_type_code_idx;

ALTER TABLE public.products
	DROP COLUMN IF EXISTS eurocode_glass_type_code;

DROP TABLE IF EXISTS public.eurocode_glass_types;

COMMIT;
