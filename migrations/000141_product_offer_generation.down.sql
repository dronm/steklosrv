BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN ('productOffer.generate', 'productOfferDraft.list');

DELETE FROM public.permissions
WHERE code IN ('productOffer.generate', 'productOfferDraft.list');

DROP VIEW IF EXISTS public.product_offer_marketplace_drafts_list;

DROP TABLE IF EXISTS public.product_offer_marketplace_cards;
DROP TABLE IF EXISTS public.product_offer_marketplace_drafts;

DROP TRIGGER IF EXISTS card_templates_capture_revision ON public.card_templates;
DROP FUNCTION IF EXISTS public.card_template_capture_revision();
DROP FUNCTION IF EXISTS public.card_template_snapshot(integer);
DROP TABLE IF EXISTS public.card_template_revisions;

DROP VIEW IF EXISTS public.product_offers_list;

ALTER TABLE public.product_offers
	DROP CONSTRAINT IF EXISTS product_offers_generation_attempts_check,
	DROP CONSTRAINT IF EXISTS product_offers_generation_state_check,
	DROP COLUMN IF EXISTS generation_attempts,
	DROP COLUMN IF EXISTS generated_at,
	DROP COLUMN IF EXISTS generation_error,
	DROP COLUMN IF EXISTS generation_state;

DROP INDEX IF EXISTS public.vehicle_group_product_distributions_source_idx;

ALTER TABLE public.vehicle_group_product_distributions
	DROP COLUMN IF EXISTS source_distribution_id;

CREATE VIEW public.product_offers_list AS
SELECT
	offer.id,
	offer.product_vehicle_group_id,
	binding.product_id,
	binding.vehicle_group_id,
	offer.seller_article_num,
	offer.title,
	offer.description,
	offer.media_set_id,
	public.products_ref(product) AS product,
	public.vehicle_groups_ref(vehicle_group) AS vehicle_group,
	CASE
		WHEN media_set.id IS NULL THEN NULL
		ELSE json_build_object(
			'keys', json_build_object('id', media_set.id),
			'descr', media_set.name,
			'dataType', 'media_sets'
		)
	END AS media_set,
	offer.is_active,
	offer.created_at,
	offer.updated_at,
	concat_ws(
		' ',
		offer.id::text,
		offer.seller_article_num,
		offer.title,
		offer.description,
		product.article_num,
		product.description,
		vehicle_group.article_num,
		vehicle_group.name_cache,
		media_set.name
	) AS search_column
FROM public.product_offers AS offer
JOIN public.product_vehicle_groups AS binding
	ON binding.id = offer.product_vehicle_group_id
JOIN public.products AS product
	ON product.id = binding.product_id
JOIN public.vehicle_groups AS vehicle_group
	ON vehicle_group.id = binding.vehicle_group_id
LEFT JOIN public.media_sets AS media_set
	ON media_set.id = offer.media_set_id;

COMMIT;
