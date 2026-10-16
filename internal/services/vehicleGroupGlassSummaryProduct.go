package services

// vehicleGroupGlassSummaryProductProjectionSQL is a correlated product-option
// projection shared by the Glasses table and the Photos first-product summary.
// Both callers supply the products table as "product". Feature presence and
// parameter selection intentionally follow the existing Glasses table rules.
const vehicleGroupGlassSummaryProductProjectionSQL = `
	SELECT
		COALESCE('acoustic'::public.glass_property = ANY(product.glass_property), false) AS acoustic,
		COALESCE('athermal'::public.glass_property = ANY(product.glass_property), false) AS athermal,
		COALESCE('solar_control'::public.glass_property = ANY(product.glass_property), false) AS solar_control,
		COALESCE('hud'::public.glass_property = ANY(product.glass_property), false) AS projection,
		sun_strip.name_short AS sun_strip,
		product.vehicle_steering_position_code AS steering,
		COALESCE(feature.rain_sensor, false) AS rain_sensor,
		COALESCE(feature.light_sensor, false) AS light_sensor,
		COALESCE(feature.humidity_sensor, false) AS humidity_sensor,
		COALESCE(feature.adas_camera, false) AS camera,
		camera_count.integer_value AS camera_count,
		COALESCE(feature.camera_heat, false) AS camera_heat,
		COALESCE(feature.wiper_heat, false) AS wiper_heat,
		COALESCE(feature.full_heat_wire, false) AS full_heat_wire,
		COALESCE(feature.full_heat_film, false) AS full_heat_film,
		COALESCE(feature.antenna, false) AS antenna,
		COALESCE(feature.era_glonass_antenna, false) AS era_antenna,
		COALESCE(feature.gps_antenna, false) AS gps_antenna,
		COALESCE(feature.tv_antenna, false) AS tv_antenna
	FROM (VALUES (1)) AS summary_anchor(value)
	LEFT JOIN public.sun_strip_colors AS sun_strip
		ON sun_strip.id = product.sun_strip_color_id
	LEFT JOIN LATERAL (
		SELECT
			bool_or(feature_item.value->>'glass_feature_code' = 'rain_sensor') AS rain_sensor,
			bool_or(feature_item.value->>'glass_feature_code' = 'light_sensor') AS light_sensor,
			bool_or(feature_item.value->>'glass_feature_code' = 'humidity_sensor') AS humidity_sensor,
			bool_or(feature_item.value->>'glass_feature_code' = 'adas_camera') AS adas_camera,
			bool_or(feature_item.value->>'glass_feature_code' = 'camera_heat') AS camera_heat,
			bool_or(feature_item.value->>'glass_feature_code' = 'wiper_heat') AS wiper_heat,
			bool_or(feature_item.value->>'glass_feature_code' = 'full_heat_wire') AS full_heat_wire,
			bool_or(feature_item.value->>'glass_feature_code' = 'full_heat_film') AS full_heat_film,
			bool_or(feature_item.value->>'glass_feature_code' = 'antenna') AS antenna,
			bool_or(feature_item.value->>'glass_feature_code' = 'era_glonass_antenna') AS era_glonass_antenna,
			bool_or(feature_item.value->>'glass_feature_code' = 'gps_antenna') AS gps_antenna,
			bool_or(feature_item.value->>'glass_feature_code' = 'tv_antenna') AS tv_antenna
		FROM jsonb_array_elements(
			CASE
				WHEN jsonb_typeof(product.features) = 'array' THEN product.features
				ELSE '[]'::jsonb
			END
		) AS feature_item(value)
		WHERE COALESCE(feature_item.value->'value', 'true'::jsonb) <> 'false'::jsonb
	) AS feature ON true
	LEFT JOIN LATERAL (
		SELECT parameter_value.integer_value
		FROM public.product_feature_parameter_values AS parameter_value
		WHERE parameter_value.product_id = product.id
			AND parameter_value.parameter_code = 'camera_count'
			AND parameter_value.integer_value IS NOT NULL
		ORDER BY parameter_value.line_num, parameter_value.id
		LIMIT 1
	) AS camera_count ON true
`
