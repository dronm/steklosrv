begin;
	ALTER TABLE public.products_agc ADD COLUMN search_column tsvector;
		
	CREATE INDEX products_agc_search_idx
	ON products_agc USING gin(search_column);

commit;
