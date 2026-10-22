BEGIN;

ALTER TABLE public.marketplaces
	ADD COLUMN title_max_length integer CHECK (title_max_length > 0),
	ADD COLUMN supports_postpayment boolean NOT NULL DEFAULT false,
	ADD COLUMN supports_installments boolean NOT NULL DEFAULT false,
	ADD COLUMN supports_wholesale_discount boolean NOT NULL DEFAULT false,
	ADD COLUMN supports_fitting boolean NOT NULL DEFAULT false,
	ADD COLUMN supports_return_guarantee boolean NOT NULL DEFAULT false,
	ADD COLUMN supports_packaging boolean NOT NULL DEFAULT false,
	ADD COLUMN supports_gift boolean NOT NULL DEFAULT false,
	ADD COLUMN supports_delivery boolean NOT NULL DEFAULT false;

UPDATE public.marketplaces
SET
	title_max_length = CASE code WHEN 'drom' THEN 180 WHEN 'avito' THEN 90 ELSE NULL END,
	supports_postpayment = code IN ('avito'),
	supports_installments = code IN ('site'),
	supports_wholesale_discount = code IN ('site', 'drom'),
	supports_fitting = code IN ('site', 'drom', 'avito'),
	supports_return_guarantee = code IN ('site', 'drom', 'avito'),
	supports_packaging = code IN ('site', 'drom', 'avito'),
	supports_gift = code IN ('site', 'drom', 'avito'),
	supports_delivery = code IN ('site')
WHERE code IN ('site', 'drom', 'avito');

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

COMMIT;
