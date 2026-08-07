BEGIN;

-- A glass can have only one moulding configuration. The previous catalogue
-- definition incorrectly exposed this parameter as a multi-value selector.
-- Disable the override trigger while converting the old JSON representation:
-- stale overrides may no longer be applicable to the product's current feature
-- set, but their representation still has to remain structurally valid.
ALTER TABLE public.product_feature_parameter_overrides
	DISABLE TRIGGER product_feature_parameter_override_validate;

UPDATE public.glass_feature_parameters
SET allows_multiple = false
WHERE code = 'moulding_type';

-- Older UI versions stored catalogue overrides as JSON arrays because the
-- parameter was marked as multi-valued. Preserve the first selected value and
-- convert the override to the scalar representation used by single-value
-- catalogue parameters.
UPDATE public.product_feature_parameter_overrides
SET
	value = to_jsonb(value->>0),
	updated_at = now()
WHERE parameter_code = 'moulding_type'
	AND NOT is_removed
	AND jsonb_typeof(value) = 'array'
	AND jsonb_array_length(value) > 0;

-- An empty array was never a valid selection. Treat it as an explicit removal
-- if such legacy data exists.
UPDATE public.product_feature_parameter_overrides
SET
	value = NULL,
	is_removed = true,
	updated_at = now()
WHERE parameter_code = 'moulding_type'
	AND NOT is_removed
	AND jsonb_typeof(value) = 'array'
	AND jsonb_array_length(value) = 0;

ALTER TABLE public.product_feature_parameter_overrides
	ENABLE TRIGGER product_feature_parameter_override_validate;

-- Keep one effective value per product. Ordering matches the service output:
-- line_num first, then the row identity as a deterministic tie-breaker.
WITH ranked AS (
	SELECT
		id,
		row_number() OVER (
			PARTITION BY product_id, parameter_code
			ORDER BY line_num, id
		) AS row_num
	FROM public.product_feature_parameter_values
	WHERE parameter_code = 'moulding_type'
)
DELETE FROM public.product_feature_parameter_values AS value
USING ranked
WHERE value.id = ranked.id
	AND ranked.row_num > 1;

COMMIT;
