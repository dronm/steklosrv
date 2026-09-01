BEGIN;

DROP TRIGGER IF EXISTS glass_colors_restrict_referenced_delete_trigger ON public.glass_colors;
DROP FUNCTION IF EXISTS public.glass_colors_restrict_referenced_change();
DROP TRIGGER IF EXISTS product_brands_validate_glass_colors_on_group_change_trigger ON public.product_brands;
DROP FUNCTION IF EXISTS public.product_brands_validate_glass_colors_on_group_change();
DROP TRIGGER IF EXISTS products_validate_glass_color_trigger ON public.products;
DROP FUNCTION IF EXISTS public.products_validate_glass_color();

CREATE OR REPLACE FUNCTION glass_colors_ref(glass_colors)
  RETURNS json AS
$$
	SELECT
		CASE WHEN $1 IS NULL THEN NULL
		ELSE
			json_build_object(
				'keys', json_build_object('code', $1.code),
				'descr', COALESCE(
					NULLIF(btrim($1.name), ''),
					NULLIF(btrim($1.code), '')
				)
			)
		END;
$$
  LANGUAGE sql VOLATILE COST 100;

-- VIEW: public.products_list

CREATE OR REPLACE VIEW public.products_list AS
	SELECT
		product.id
		,product.product_source
		,product.product_source_code
		,json_build_object(
			'keys', json_build_object(
				'product_source', product.product_source,
				'product_source_code', product.product_source_code
			),
			'descr', COALESCE(
				NULLIF(btrim(source_agc.attrs->>'name'), ''),
				product.product_source_code
			)
		) AS source
		,product.eurocode
		,product.article_num
		,product.product_brand_id
		,product_brands_ref(product_brand) AS product_brand
		,product_brands_ref(original_product_brand) AS original_product_brand
		,product.original_product_brand_id
		,product.primary_original_num
		,COALESCE(product_class.descr, '') AS product_class_descr
		,product.supplier_id
		,suppliers_ref(supplier) AS supplier
		,product.description
		,product.product_kind_id
		,product_kinds_ref(product_kind) AS product_kind
		,product.glass_manufacturing_type_code
		,glass_manufacturing_types_ref(glass_manufacturing_type) AS glass_manufacturing_type
		,product.glass_mount_type_code
		,glass_mount_types_ref(glass_mount_type) AS glass_mount_type
		,product.vehicle_steering_position_code
		,vehicle_steering_positions_ref(vehicle_steering_position) AS vehicle_steering_position
		,product.glass_color_code
		,glass_colors_ref(glass_color) AS glass_color
		,product.sun_strip_color_code
		,sun_strip_colors_ref(sun_strip_color) AS sun_strip_color
		,product.glass_change_code
		,glass_changes_ref(glass_change) AS glass_change
		,product.processing_comment
		,product.is_active
		,product.created_at
		,product.updated_at
		,concat_ws(
			' ',
			product.id::text,
			product.product_source::text,
			product.product_source_code,
			source_agc.attrs->>'name',
			product.eurocode,
			product.article_num,
			product_brand.code,
			product_brand.name,
			original_product_brand.code,
			original_product_brand.name,
			product.primary_original_num,
			product_class.descr,
			supplier.name,
			product.description,
			product_kind.code,
			product_kind.name,
			glass_manufacturing_type.name,
			glass_mount_type.name,
			vehicle_steering_position.name,
			glass_color.name,
			sun_strip_color.name,
			glass_change.name,
			product.processing_comment
		) AS search_column
	FROM public.products AS product
	LEFT JOIN public.products_agc AS source_agc
		ON product.product_source = 'agc_catalogue'::public.product_sources
		AND source_agc.agc_code = product.product_source_code
	LEFT JOIN public.product_brands AS product_brand
		ON product_brand.id = product.product_brand_id
	LEFT JOIN public.product_brands AS original_product_brand
		ON original_product_brand.id = product.original_product_brand_id
	LEFT JOIN public.suppliers AS supplier
		ON supplier.id = product.supplier_id
	LEFT JOIN public.product_kinds AS product_kind
		ON product_kind.id = product.product_kind_id
	LEFT JOIN public.glass_manufacturing_types AS glass_manufacturing_type
		ON glass_manufacturing_type.code = product.glass_manufacturing_type_code
	LEFT JOIN public.glass_mount_types AS glass_mount_type
		ON glass_mount_type.code = product.glass_mount_type_code
	LEFT JOIN public.vehicle_steering_positions AS vehicle_steering_position
		ON vehicle_steering_position.code = product.vehicle_steering_position_code
	LEFT JOIN public.glass_colors AS glass_color
		ON glass_color.code = product.glass_color_code
	LEFT JOIN public.sun_strip_colors AS sun_strip_color
		ON sun_strip_color.code = product.sun_strip_color_code
	LEFT JOIN public.glass_changes AS glass_change
		ON glass_change.code = product.glass_change_code
	LEFT JOIN LATERAL (
		SELECT string_agg(
			COALESCE(
				NULLIF(btrim(product_class_ref.name), ''),
				product_class_item.value->>'code'
			),
			', '
			ORDER BY product_class_item.ordinality
		) AS descr
		FROM jsonb_array_elements(
			COALESCE(product.product_class, '[]'::jsonb)
		) WITH ORDINALITY AS product_class_item(value, ordinality)
		LEFT JOIN public.product_classes AS product_class_ref
			ON product_class_ref.code = product_class_item.value->>'code'
		WHERE product_class_item.value->>'is_selected' = 'true'
	) AS product_class ON true
	ORDER BY product.id;


-- Ensure every code has a group-1 row before collapsing the grouped catalogue.
INSERT INTO public.glass_colors (code, name, product_group_id)
SELECT DISTINCT ON (code)
	code,
	name,
	1
FROM public.glass_colors
ORDER BY code, product_group_id
ON CONFLICT (code, product_group_id) DO NOTHING;

DELETE FROM public.glass_colors
WHERE product_group_id <> 1;

ALTER TABLE public.glass_colors
	DROP CONSTRAINT glass_colors_pkey,
	DROP CONSTRAINT glass_colors_product_group_id_fkey,
	DROP COLUMN product_group_id;

ALTER TABLE public.glass_colors
	ADD CONSTRAINT glass_colors_pkey PRIMARY KEY (code);

ALTER TABLE public.products
	ADD CONSTRAINT products_glass_color_code_fkey
	FOREIGN KEY (glass_color_code)
	REFERENCES public.glass_colors(code);

UPDATE public.eurocode_glass_types AS glass_type
SET name = original.name
FROM (
	VALUES
		('A', 'Ветровое стекло'),
		('B', 'Заднее стекло'),
		('C', 'Ветровое стекло под панораму'),
		('D', 'Фурнитура к ветровому стеклу'),
		('E', 'Фурнитура к заднему стеклу'),
		('F', 'Плоское боковое стекло'),
		('G', 'Стекло крыши, люка или перегородки'),
		('H', 'Фурнитура к плоскому кузовному стеклу'),
		('L', 'Левое боковое стекло'),
		('M', 'Фурнитура к левому боковому стеклу'),
		('R', 'Правое боковое стекло'),
		('T', 'Фурнитура к правому боковому стеклу')
) AS original(code, name)
WHERE glass_type.code = original.code;

COMMIT;
