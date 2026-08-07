begin;
	ALTER TABLE public.products_agc DROP COLUMN is_new;
	ALTER TABLE public.products_agc DROP COLUMN processed;
commit;

