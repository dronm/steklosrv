BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'mediaBankEntry.create',
	'mediaBankEntry.list',
	'mediaBankEntry.detail',
	'mediaBankEntry.update',
	'mediaBankEntry.delete'
);

DELETE FROM public.permissions
WHERE code IN (
	'mediaBankEntry.create',
	'mediaBankEntry.list',
	'mediaBankEntry.detail',
	'mediaBankEntry.update',
	'mediaBankEntry.delete'
);

DROP VIEW public.media_bank_entries_list;
DROP TABLE public.media_bank_entries;
DROP FUNCTION public.media_bank_entries_before_update();

COMMIT;
