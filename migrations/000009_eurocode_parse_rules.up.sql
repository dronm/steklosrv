begin;
	
	-- ********** Adding new table from model **********
	CREATE TABLE public.eurocode_parse_rules
	(id serial NOT NULL,ind int NOT NULL,ln int NOT NULL,code text NOT NULL,descr text NOT NULL,rules jsonb,CONSTRAINT eurocode_parse_rules_pkey PRIMARY KEY (id)
	);
	
	DROP INDEX IF EXISTS eurocode_parse_rules_code_idx;
	CREATE UNIQUE INDEX eurocode_parse_rules_code_idx
	ON eurocode_parse_rules(ind,code);

commit;
