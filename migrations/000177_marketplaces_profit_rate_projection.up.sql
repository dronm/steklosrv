BEGIN;

CREATE OR REPLACE FUNCTION public.profit_rates_ref(public.profit_rates)
RETURNS json
LANGUAGE sql
IMMUTABLE
AS $$
	SELECT CASE
		WHEN ($1).id IS NULL THEN NULL
		ELSE json_build_object(
			'keys', json_build_object('id', ($1).id),
			'descr', ($1).name,
			'dataType', 'profit_rates'
		)
	END;
$$;

CREATE OR REPLACE VIEW public.marketplaces_list AS
SELECT
	market.code,
	market.name,
	market.description,
	market.is_active,
	market.sort_order,
	market.created_at,
	market.updated_at,
	market.profit_rate_id,
	public.profit_rates_ref(rate) AS profit_rate
FROM public.marketplaces AS market
LEFT JOIN public.profit_rates AS rate ON rate.id = market.profit_rate_id;

COMMIT;
