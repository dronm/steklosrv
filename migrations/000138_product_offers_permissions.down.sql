BEGIN;

REVOKE USAGE, SELECT
	ON SEQUENCE public.product_offers_id_seq
	FROM steklo;

REVOKE SELECT
	ON TABLE public.product_offers_list
	FROM steklo;

REVOKE SELECT, INSERT, UPDATE, DELETE
	ON TABLE public.product_offers
	FROM steklo;

COMMIT;
