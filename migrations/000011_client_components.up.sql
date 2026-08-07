begin;
	-- ********** Adding new table from model **********
	CREATE TABLE public.client_components
	(id serial NOT NULL,caption  varchar(250) NOT NULL,client_component_section_id int NOT NULL REFERENCES client_component_sections(id),name  varchar(250) NOT NULL,path text NOT NULL,component text NOT NULL,comment_text text,CONSTRAINT client_components_pkey PRIMARY KEY (id)
	);
	
	DROP INDEX IF EXISTS client_components_name_idx;
	CREATE UNIQUE INDEX client_components_name_idx
	ON client_components(name);

	DROP INDEX IF EXISTS client_components_caption_idx;
	CREATE UNIQUE INDEX client_components_caption_idx
	ON client_components(lower(caption));

	

commit;

