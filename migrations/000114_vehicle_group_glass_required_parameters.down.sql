BEGIN;

DROP VIEW IF EXISTS public.vehicle_group_glass_products_list;
DROP FUNCTION IF EXISTS public.product_missing_required_feature_parameter_codes(integer);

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
	product.processing_comment AS processing_comment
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
		FROM jsonb_array_elements(COALESCE(to_jsonb(product_data.features), '[]'::jsonb)) AS feature_item(value)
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

UPDATE public.glass_feature_parameter_features
SET is_required = false
WHERE (parameter_code, glass_feature_code) IN (
	('light_sensor_arrangement', 'light_sensor'),
	('sensor_shape', 'rain_sensor'),
	('sensor_shape', 'light_sensor'),
	('silkscreen_window_mount', 'silkscreen_windows'),
	('option_mount_type', 'rain_sensor'),
	('option_mount_type', 'light_sensor'),
	('option_mount_type', 'humidity_sensor'),
	('option_mount_type', 'adas_camera'),
	('option_mount_type', 'universal_mount'),
	('moulding_type', 'encapsulation'),
	('camera_count', 'adas_camera'),
	('camera_shape', 'adas_camera'),
	('camera_calibration', 'adas_camera')
);

COMMIT;
