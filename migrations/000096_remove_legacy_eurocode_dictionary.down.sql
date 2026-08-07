BEGIN;

CREATE TYPE public.eurocode_field_types AS ENUM (
	'brand',
	'model_gen',
	'glass_type',
	'accessory_type',
	'glass_color',
	'filter_strip_color',
	'body_type',
	'position',
	'options',
	'accessory'
);

CREATE TABLE public.eurocode_dictionary (
	id serial PRIMARY KEY,
	field_type public.eurocode_field_types NOT NULL,
	code text NOT NULL,
	descr_main text NOT NULL,
	descr_alt text,
	descr_short text,

	CONSTRAINT eurocode_dictionary_code_check
		CHECK (btrim(code) <> ''),
	CONSTRAINT eurocode_dictionary_descr_main_check
		CHECK (btrim(descr_main) <> ''),
	CONSTRAINT eurocode_dictionary_field_type_code_key
		UNIQUE (field_type, code)
);

INSERT INTO public.permissions (code, description)
VALUES
	('eurocodeDictionary.create', 'Create Eurocode dictionary entries'),
	('eurocodeDictionary.list', 'List Eurocode dictionary entries'),
	('eurocodeDictionary.detail', 'View a Eurocode dictionary entry'),
	('eurocodeDictionary.update', 'Update a Eurocode dictionary entry'),
	('eurocodeDictionary.delete', 'Delete a Eurocode dictionary entry')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.role_permissions (role_id, permission_code)
VALUES
	('admin', 'eurocodeDictionary.create'),
	('admin', 'eurocodeDictionary.list'),
	('admin', 'eurocodeDictionary.detail'),
	('admin', 'eurocodeDictionary.update'),
	('admin', 'eurocodeDictionary.delete')
ON CONFLICT DO NOTHING;

COMMIT;
