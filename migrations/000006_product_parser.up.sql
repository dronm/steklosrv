	CREATE TABLE public.product_parsers
	(id  varchar(100) NOT NULL,
		schedule jsonb,
		updated_at timestampTZ DEFAULT CURRENT_TIMESTAMP,
		active boolean,
		CONSTRAINT product_parsers_pkey PRIMARY KEY (id)
	);
	
	
	
	

