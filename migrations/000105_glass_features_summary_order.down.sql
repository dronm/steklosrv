BEGIN;

DROP INDEX IF EXISTS public.glass_features_summary_order_idx;

ALTER TABLE public.glass_features
	DROP CONSTRAINT IF EXISTS glass_features_summary_sort_order_check,
	DROP CONSTRAINT IF EXISTS glass_features_summary_section_check,
	DROP COLUMN IF EXISTS summary_sort_order,
	DROP COLUMN IF EXISTS summary_section;

COMMIT;
