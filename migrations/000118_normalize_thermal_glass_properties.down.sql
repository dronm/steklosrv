BEGIN;

-- Restore the legacy collapsed representation for rows not owned by a manual
-- glass_property override. The `solar_control` enum value itself is retained by
-- migration 000117 because PostgreSQL cannot remove enum values directly.
WITH recalculated AS (
	SELECT
		product.id,
		(
			CASE
				WHEN product.glass_property && ARRAY[
					'athermal'::public.glass_property,
					'solar_control'::public.glass_property
				]
					THEN ARRAY['athermal'::public.glass_property]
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
	WHERE product.glass_property && ARRAY[
		'athermal'::public.glass_property,
		'solar_control'::public.glass_property
	]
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
