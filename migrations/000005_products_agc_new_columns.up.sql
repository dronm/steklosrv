begin;	
		ALTER TABLE public.products_agc ADD COLUMN is_new bool DEFAULT TRUE,
		ADD COLUMN processed bool DEFAULT FALSE;
commit;
