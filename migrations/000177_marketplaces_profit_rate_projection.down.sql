BEGIN;

DROP VIEW IF EXISTS public.marketplaces_list;
DROP FUNCTION IF EXISTS public.profit_rates_ref(public.profit_rates);

COMMIT;
