-- VIEW: public.vehicle_group_product_distributions_list

CREATE OR REPLACE VIEW public.vehicle_group_product_distributions_list AS
SELECT
	distribution.id,
	distribution.vehicle_group_id,
	public.vehicle_groups_ref(vehicle_group) AS vehicle_group,
	distribution.whole_group_selected,
	COALESCE(variants.ids, '{}'::integer[]) AS vehicle_group_variant_ids,
	COALESCE(bodies.ids, '{}'::integer[]) AS vehicle_group_body_ids,
	COALESCE(products.ids, '{}'::integer[]) AS product_ids,
	COALESCE(products.item_count, 0)::integer AS product_count,
	distribution.created_by,
	creator.name AS created_by_name,
	distribution.created_at
FROM public.vehicle_group_product_distributions AS distribution
JOIN public.vehicle_groups AS vehicle_group
	ON vehicle_group.id = distribution.vehicle_group_id
LEFT JOIN public.users AS creator
	ON creator.id = distribution.created_by
LEFT JOIN LATERAL (
	SELECT array_agg(item.vehicle_group_variant_id ORDER BY item.vehicle_group_variant_id) AS ids
	FROM public.vehicle_group_product_distribution_variants AS item
	WHERE item.distribution_id = distribution.id
) AS variants ON true
LEFT JOIN LATERAL (
	SELECT array_agg(item.vehicle_group_body_id ORDER BY item.vehicle_group_body_id) AS ids
	FROM public.vehicle_group_product_distribution_bodies AS item
	WHERE item.distribution_id = distribution.id
) AS bodies ON true
LEFT JOIN LATERAL (
	SELECT
		array_agg(item.product_id ORDER BY item.line_num, item.product_id) AS ids,
		count(*) AS item_count
	FROM public.product_vehicle_groups AS item
	WHERE item.distribution_id = distribution.id
) AS products ON true;
