BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN ('siteCard.list', 'siteCard.detail', 'siteCard.save');
DELETE FROM public.permissions
WHERE code IN ('siteCard.list', 'siteCard.detail', 'siteCard.save');

DROP TABLE public.site_card_revision_assets;
DROP TABLE public.site_card_revisions;
DROP TABLE public.site_cards;
DROP FUNCTION public.site_card_revisions_protect_history();
DROP FUNCTION public.site_cards_protect_identity();

ALTER TABLE public.vehicle_group_photo_variants
	DROP CONSTRAINT vehicle_group_photo_variants_site_card_scope_key;

COMMIT;
