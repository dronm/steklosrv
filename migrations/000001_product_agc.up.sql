	CREATE TABLE public.products_agc
	(agc_code text NOT NULL,
		attrs jsonb NOT NULL, 
		updated_at timestamp with time zone default current_timestamp,
		attrs_hash text,
		CONSTRAINT product_agc_pkey PRIMARY KEY (agc_code)
	);

