BEGIN;

-- Prevent distribution or generation from modifying these tables during cleanup.
LOCK TABLE
	public.product_offer_marketplace_cards,
	public.product_offer_marketplace_drafts,
	public.product_offers,
	public.product_vehicle_group_variants,
	public.product_vehicle_group_bodies,
	public.product_vehicle_groups,
	public.vehicle_group_product_distribution_variants,
	public.vehicle_group_product_distribution_bodies,
	public.vehicle_group_product_distributions
IN ACCESS EXCLUSIVE MODE;

-- Inspect what will be removed.
SELECT 'marketplace_cards' AS table_name, count(*) AS row_count
FROM public.product_offer_marketplace_cards

UNION ALL

SELECT 'marketplace_drafts', count(*)
FROM public.product_offer_marketplace_drafts

UNION ALL

SELECT 'product_offers', count(*)
FROM public.product_offers

UNION ALL

SELECT 'product_vehicle_group_variants', count(*)
FROM public.product_vehicle_group_variants

UNION ALL

SELECT 'product_vehicle_group_bodies', count(*)
FROM public.product_vehicle_group_bodies

UNION ALL

SELECT 'product_vehicle_groups', count(*)
FROM public.product_vehicle_groups

UNION ALL

SELECT 'distribution_variants', count(*)
FROM public.vehicle_group_product_distribution_variants

UNION ALL

SELECT 'distribution_bodies', count(*)
FROM public.vehicle_group_product_distribution_bodies

UNION ALL

SELECT 'distributions', count(*)
FROM public.vehicle_group_product_distributions

ORDER BY table_name;

-- Published cards reference drafts using ON DELETE RESTRICT,
-- so cards must be removed first.
DELETE FROM public.product_offer_marketplace_cards;
DELETE FROM public.product_offer_marketplace_drafts;
DELETE FROM public.product_offers;

-- Effective binding hierarchy.
DELETE FROM public.product_vehicle_group_variants;
DELETE FROM public.product_vehicle_group_bodies;
DELETE FROM public.product_vehicle_groups;

-- Distribution selection snapshots.
DELETE FROM public.vehicle_group_product_distribution_variants;
DELETE FROM public.vehicle_group_product_distribution_bodies;

-- Break links between distributions copied to analogue groups.
UPDATE public.vehicle_group_product_distributions
SET source_distribution_id = NULL
WHERE source_distribution_id IS NOT NULL;

DELETE FROM public.vehicle_group_product_distributions;

-- Verify the preserved primary entities.
SELECT
	(SELECT count(*) FROM public.products) AS products_remaining,
	(SELECT count(*) FROM public.vehicle_groups) AS vehicle_groups_remaining,
	(SELECT count(*) FROM public.product_vehicle_groups) AS bindings_remaining,
	(SELECT count(*) FROM public.product_offers) AS offers_remaining,
	(SELECT count(*) FROM public.product_offer_marketplace_drafts) AS drafts_remaining;

COMMIT;
