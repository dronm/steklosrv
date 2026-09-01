BEGIN;

GRANT SELECT, INSERT, UPDATE, DELETE
	ON TABLE public.product_offers
	TO steklo;

GRANT SELECT
	ON TABLE public.product_offers_list
	TO steklo;

GRANT USAGE, SELECT
	ON SEQUENCE public.product_offers_id_seq
	TO steklo;

COMMIT;
