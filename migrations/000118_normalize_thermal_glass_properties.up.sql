BEGIN;

-- Previous resolver versions collapsed both source-property terms into
-- `athermal`. Recalculate only the thermal subset from the stored supplier
-- properties text. Other properties keep their existing order and values.
-- Explicit manual glass_property overrides remain authoritative.
WITH recalculated AS (
	SELECT
		product.id,
		(
			CASE
				WHEN lower(COALESCE(product.source_features, '')) LIKE '%атерм%'
					THEN ARRAY['athermal'::public.glass_property]
				ELSE ARRAY[]::public.glass_property[]
			END
			|| CASE
				WHEN lower(COALESCE(product.source_features, '')) LIKE '%детерм%'
					THEN ARRAY['solar_control'::public.glass_property]
				ELSE ARRAY[]::public.glass_property[]
			END
			|| COALESCE(non_thermal.values, ARRAY[]::public.glass_property[])
		) AS glass_property
	FROM public.products AS product
	LEFT JOIN LATERAL (
		SELECT array_agg(item.value ORDER BY item.ordinality) AS values
		FROM unnest(product.glass_property) WITH ORDINALITY AS item(value, ordinality)
		WHERE item.value NOT IN (
			'athermal'::public.glass_property,
			'solar_control'::public.glass_property
		)
	) AS non_thermal ON true
	WHERE (
		lower(COALESCE(product.source_features, '')) LIKE '%атерм%'
		OR lower(COALESCE(product.source_features, '')) LIKE '%детерм%'
	)
	AND NOT EXISTS (
		SELECT 1
		FROM public.product_field_overrides AS override
		WHERE override.product_id = product.id
			AND override.field_name = 'glass_property'
	)
)
UPDATE public.products AS product
SET
	glass_property = recalculated.glass_property,
	updated_at = now()
FROM recalculated
WHERE product.id = recalculated.id
	AND product.glass_property IS DISTINCT FROM recalculated.glass_property;

COMMIT;
