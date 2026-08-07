BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN (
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

COMMIT;
