BEGIN;

DELETE FROM public.role_permissions
WHERE role_id = 'admin'
	AND permission_code IN (
		'eurocodeDictionary.create',
		'eurocodeDictionary.list',
		'eurocodeDictionary.detail',
		'eurocodeDictionary.update',
		'eurocodeDictionary.delete'
	);

DELETE FROM public.permissions
WHERE code IN (
	'eurocodeDictionary.create',
	'eurocodeDictionary.list',
	'eurocodeDictionary.detail',
	'eurocodeDictionary.update',
	'eurocodeDictionary.delete'
);

DROP TABLE IF EXISTS public.eurocode_dictionary;
DROP TYPE IF EXISTS public.eurocode_field_types;

CREATE TABLE public.eurocode_parse_rules (
	id serial NOT NULL,
	ind int NOT NULL,
	ln int NOT NULL,
	code text NOT NULL,
	descr text NOT NULL,
	rules jsonb,
	CONSTRAINT eurocode_parse_rules_pkey PRIMARY KEY (id)
);

CREATE UNIQUE INDEX eurocode_parse_rules_code_idx
	ON public.eurocode_parse_rules(ind, code);

COMMIT;
