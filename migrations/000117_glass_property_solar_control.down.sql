BEGIN;

DROP VIEW IF EXISTS public.vehicle_group_glass_products_list;

ALTER TABLE public.products
	ALTER COLUMN glass_property DROP DEFAULT;

ALTER TYPE public.glass_property
	RENAME TO glass_property_with_solar_control;

CREATE TYPE public.glass_property AS ENUM (
	'athermal',
	'acoustic',
	'hud',
	'hydrophobic'
);

-- A physical rollback cannot preserve the distinct determal meaning. Map it to
-- the legacy athermal value before removing the extended enum type.
ALTER TABLE public.products
	ALTER COLUMN glass_property TYPE public.glass_property[]
	USING replace(
		glass_property::text,
		'solar_control',
		'athermal'
	)::public.glass_property[];

ALTER TABLE public.products
	ALTER COLUMN glass_property SET DEFAULT '{}'::public.glass_property[];

DROP TYPE public.glass_property_with_solar_control;

COMMENT ON TYPE public.glass_property IS
	'Vehicle glass properties: athermal, acoustic, head-up display support, hydrophobic coating';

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
