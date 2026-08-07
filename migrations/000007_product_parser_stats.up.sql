begin;


	CREATE TABLE public.product_parser_stats
	(id serial NOT NULL,
		parser_id  varchar(100) REFERENCES product_parsers(id),
		started_at timestampTZ,
		finished_at timestampTZ,
		new_items int,
		updated_items int,
		downloaded_picts int,
		error text,
		CONSTRAINT product_parser_stats_pkey PRIMARY KEY (id)
	);

	CREATE INDEX product_parser_stats_finished_idx
	ON product_parser_stats(finished_at);

commit;
