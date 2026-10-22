CREATE OR REPLACE VIEW public.marketplaces_detail AS
SELECT
	market.code,
	market.name,
	market.description,
	market.is_active,
	market.sort_order,
	market.created_at,
	market.updated_at,
	market.profit_rate_id,
	public.profit_rates_ref(rate) AS profit_rate,
	market.title_max_length,
	market.supports_postpayment,
	market.supports_installments,
	market.supports_wholesale_discount,
	market.supports_fitting,
	market.supports_return_guarantee,
	market.supports_packaging,
	market.supports_gift,
	market.supports_delivery
FROM public.marketplaces AS market
LEFT JOIN public.profit_rates AS rate ON rate.id = market.profit_rate_id;
