BEGIN;

DROP VIEW IF EXISTS public.vehicle_group_glass_products_list;
DROP VIEW IF EXISTS public.products_list;

DROP TRIGGER IF EXISTS sun_strip_colors_validate_referenced_scope_change_trigger ON public.sun_strip_colors;
DROP FUNCTION IF EXISTS public.sun_strip_colors_validate_referenced_scope_change();
DROP TRIGGER IF EXISTS products_validate_sun_strip_color_trigger ON public.products;
DROP FUNCTION IF EXISTS public.products_validate_sun_strip_color();

-- Restore the brand-group guard to its pre-sun-strip behavior.
CREATE OR REPLACE FUNCTION public.product_brands_validate_glass_colors_on_group_change()
RETURNS trigger AS
$$
BEGIN
	IF NEW.brand_group_id IS DISTINCT FROM OLD.brand_group_id
		AND EXISTS (
			SELECT 1
			FROM public.products AS product
			JOIN public.glass_colors AS color
				ON color.id = product.glass_color_id
			WHERE product.product_brand_id = NEW.id
				AND product.glass_color_id IS NOT NULL
				AND color.product_group_id IS DISTINCT FROM NEW.brand_group_id
		) THEN
		RAISE EXCEPTION
			'product brand % cannot be moved to group % because some product glass colors belong to another group',
			NEW.id,
			NEW.brand_group_id
			USING ERRCODE = '23503';
	END IF;

	RETURN NEW;
END;
$$ LANGUAGE plpgsql;

ALTER TABLE public.products
	ADD COLUMN sun_strip_color_code text;

UPDATE public.products AS product
SET sun_strip_color_code = color.code
FROM public.sun_strip_colors AS color
WHERE color.id = product.sun_strip_color_id;

UPDATE public.product_field_overrides AS override
SET
	field_name = 'sun_strip_color_code',
	value = to_jsonb(color.code)
FROM public.sun_strip_colors AS color
WHERE override.field_name = 'sun_strip_color_id'
	AND override.value <> 'null'::jsonb
	AND color.id = (override.value #>> '{}')::integer;

UPDATE public.product_field_overrides
SET field_name = 'sun_strip_color_code'
WHERE field_name = 'sun_strip_color_id'
	AND value = 'null'::jsonb;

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
			'glass_color_id',
			'sun_strip_color_code',
			'source_tech_data',
			'source_features',
			'eurocode_features',
			'glass_change_code',
			'sens_camera_window'
		)
	);

ALTER TABLE public.products
	DROP CONSTRAINT products_sun_strip_color_id_fkey;

DROP INDEX IF EXISTS public.products_sun_strip_color_id_idx;

ALTER TABLE public.products
	DROP COLUMN sun_strip_color_id;

-- Collapse group/type variants to one legacy row per code, preferring group 1 / type A.
DELETE FROM public.sun_strip_colors AS color
USING (
	SELECT id
	FROM (
		SELECT
			id,
			row_number() OVER (
				PARTITION BY code
				ORDER BY
					(product_brand_group_id = 1 AND eurocode_glass_type_code = 'A') DESC,
					id
			) AS row_num
		FROM public.sun_strip_colors
	) AS ranked
	WHERE ranked.row_num > 1
) AS duplicate
WHERE color.id = duplicate.id;

ALTER TABLE public.sun_strip_colors
	DROP CONSTRAINT sun_strip_colors_code_group_type_uq,
	DROP CONSTRAINT sun_strip_colors_product_brand_group_id_fkey,
	DROP CONSTRAINT sun_strip_colors_eurocode_glass_type_code_fkey,
	DROP CONSTRAINT sun_strip_colors_pkey,
	DROP COLUMN product_brand_group_id,
	DROP COLUMN eurocode_glass_type_code,
	DROP COLUMN id,
	ADD CONSTRAINT sun_strip_colors_pkey PRIMARY KEY (code);

ALTER TABLE public.products
	ADD CONSTRAINT products_sun_strip_color_code_fkey
		FOREIGN KEY (sun_strip_color_code)
		REFERENCES public.sun_strip_colors(code);

CREATE OR REPLACE FUNCTION public.sun_strip_colors_ref(sun_strip_colors)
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
		,product.glass_color_id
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
			glass_color.code,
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
		ON glass_color.id = product.glass_color_id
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

-- VIEW: public.vehicle_group_glass_products_list

CREATE OR REPLACE VIEW public.vehicle_group_glass_products_list AS
SELECT
	vehicle_group.id AS vehicle_group_id,
	product.id,
	product.product_source,
	product.product_source_code,
	product.source,
	product.eurocode,
	product.article_num,
	product.product_brand_id,
	product.product_brand,
	product.product_class_descr,
	product.supplier_id,
	product.supplier,
	product.description,
	product.product_kind_id,
	product.product_kind,
	COALESCE(technical_summary.summary, '') AS technical_data_summary,
	product.is_active,
	product.updated_at,
	concat_ws(
		' ',
		product.search_column,
		technical_summary.summary
	) AS search_column,
	product.processing_comment AS processing_comment,
	cardinality(public.product_missing_required_feature_parameter_codes(product.id)) > 0
		AS has_missing_required_parameters
FROM public.vehicle_groups AS vehicle_group
JOIN public.products_list AS product
	ON product.is_active
	AND vehicle_group.eurocode IS NOT NULL
	AND length(btrim(vehicle_group.eurocode)) >= 4
	AND product.eurocode IS NOT NULL
	AND length(btrim(product.eurocode)) >= 4
	AND left(upper(btrim(product.eurocode)), 4)
		= left(upper(btrim(vehicle_group.eurocode)), 4)
JOIN public.products AS product_data
	ON product_data.id = product.id
LEFT JOIN public.vehicle_steering_positions AS steering
	ON steering.code = product_data.vehicle_steering_position_code
LEFT JOIN public.sun_strip_colors AS sun_strip
	ON sun_strip.code = product_data.sun_strip_color_code
LEFT JOIN LATERAL (
	SELECT string_agg(summary_item.label, ', ' ORDER BY summary_item.sort_order, summary_item.label) AS summary
	FROM (
		SELECT
			feature_ref.summary_sort_order AS sort_order,
			feature_ref.name_short AS label
		FROM jsonb_array_elements(
			CASE
				WHEN jsonb_typeof(product_data.features) = 'array' THEN product_data.features
				ELSE '[]'::jsonb
			END
		) AS feature_item(value)
		JOIN public.glass_features AS feature_ref
			ON feature_ref.code = feature_item.value->>'glass_feature_code'
		WHERE feature_ref.summary_section IN ('option', 'camera', 'heating')
			AND CASE jsonb_typeof(feature_item.value->'value')
				WHEN 'boolean' THEN (feature_item.value->>'value')::boolean
				WHEN 'null' THEN false
				ELSE COALESCE(NULLIF(btrim(feature_item.value->>'value'), ''), '') <> ''
			END

		UNION ALL

		SELECT
			400,
			COALESCE(NULLIF(btrim(steering.name), ''), product_data.vehicle_steering_position_code)
		WHERE product_data.vehicle_steering_position_code IS NOT NULL

		UNION ALL

		SELECT
			COALESCE(property_ref.summary_sort_order, 500 + property_item.ordinality::integer),
			COALESCE(NULLIF(btrim(property_ref.name_short), ''), property_item.code::text)
		FROM unnest(COALESCE(product_data.glass_property, '{}'::public.glass_property[]))
			WITH ORDINALITY AS property_item(code, ordinality)
		LEFT JOIN public.glass_features AS property_ref
			ON property_ref.code = property_item.code::text

		UNION ALL

		SELECT
			600,
			concat_ws(
				' ',
				'полоса',
				COALESCE(NULLIF(btrim(sun_strip.name), ''), product_data.sun_strip_color_code)
			)
		WHERE product_data.sun_strip_color_code IS NOT NULL
	) AS summary_item
) AS technical_summary ON true
WHERE NOT EXISTS (
	SELECT 1
	FROM public.product_vehicle_groups AS binding
	WHERE binding.vehicle_group_id = vehicle_group.id
		AND binding.product_id = product.id
);

COMMIT;
