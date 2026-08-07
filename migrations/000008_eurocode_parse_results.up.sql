
	
	-- ********** Adding new table from model **********
	CREATE TABLE public.eurocode_parse_results
	(agc_code text NOT NULL,created_at timestampTZ
			DEFAULT CURRENT_TIMESTAMP NOT NULL,error text,result bool
			DEFAULT FALSE,CONSTRAINT eurocode_parse_results_pkey PRIMARY KEY (agc_code,created_at)
	);

