begin;
	
	-- ********** Adding new table from model **********
	CREATE TABLE public.client_component_sections
	(id serial NOT NULL,
	name  varchar(250) NOT NULL,
	CONSTRAINT client_component_sections_pkey PRIMARY KEY (id)
	);
	
	DROP INDEX IF EXISTS client_components_sections_name_idx;
	CREATE UNIQUE INDEX client_components_sections_name_idx
	ON client_component_sections(lower(name));


commit;

