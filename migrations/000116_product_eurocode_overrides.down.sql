BEGIN;

ALTER TABLE public.product_eurocode_history
	DROP COLUMN IF EXISTS created_by;

DROP TABLE IF EXISTS public.product_eurocode_overrides;

COMMIT;
