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
		,original_numbers.primary_original_num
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
		,product.glass_color_id
		,glass_colors_ref(glass_color) AS glass_color
		,product.sun_strip_color_id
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
			original_numbers.search_text,
			product_class.descr,
			supplier.name,
			product.description,
			product_kind.code,
			product_kind.name,
			glass_manufacturing_type.name,
			glass_mount_type.name,
			vehicle_steering_position.name,
			glass_color.code,
			glass_color.name,
			sun_strip_color.name,
			glass_change.name,
			product.processing_comment
		) AS search_column
		,product.original_brand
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
		ON glass_color.id = product.glass_color_id
	LEFT JOIN public.sun_strip_colors AS sun_strip_color
		ON sun_strip_color.id = product.sun_strip_color_id
	LEFT JOIN public.glass_changes AS glass_change
		ON glass_change.code = product.glass_change_code
	LEFT JOIN LATERAL (
		SELECT
			(array_agg(
				number.article_num_formatted
				ORDER BY number.is_primary DESC, number.sort_order, number.id
			))[1] AS primary_original_num,
			string_agg(
				concat_ws(' ', number.article_num, number.article_num_formatted),
				' '
				ORDER BY number.sort_order, number.id
			) AS search_text
		FROM public.product_original_numbers AS number
		WHERE number.product_id = product.id
	) AS original_numbers ON true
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
