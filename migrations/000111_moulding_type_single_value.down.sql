BEGIN;

ALTER TABLE public.product_feature_parameter_overrides
	DISABLE TRIGGER product_feature_parameter_override_validate;

UPDATE public.glass_feature_parameters
SET allows_multiple = true
WHERE code = 'moulding_type';

-- Restore the JSON representation expected by a multi-value catalogue
-- parameter. Existing effective values already remain valid as one-item sets.
UPDATE public.product_feature_parameter_overrides
SET
	value = jsonb_build_array(value),
	updated_at = now()
WHERE parameter_code = 'moulding_type'
	AND NOT is_removed
	AND jsonb_typeof(value) = 'string';

ALTER TABLE public.product_feature_parameter_overrides
	ENABLE TRIGGER product_feature_parameter_override_validate;

COMMIT;
