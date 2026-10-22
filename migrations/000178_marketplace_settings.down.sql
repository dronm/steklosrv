BEGIN;

DROP VIEW IF EXISTS public.marketplaces_detail;

ALTER TABLE public.marketplaces
	DROP COLUMN title_max_length,
	DROP COLUMN supports_postpayment,
	DROP COLUMN supports_installments,
	DROP COLUMN supports_wholesale_discount,
	DROP COLUMN supports_fitting,
	DROP COLUMN supports_return_guarantee,
	DROP COLUMN supports_packaging,
	DROP COLUMN supports_gift,
	DROP COLUMN supports_delivery;

COMMIT;
