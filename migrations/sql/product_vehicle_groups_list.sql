-- VIEW: public.product_vehicle_groups_list

CREATE OR REPLACE VIEW public.product_vehicle_groups_list AS
SELECT
	binding.id,
	binding.distribution_id,
	binding.line_num,
	binding.product_id,
	binding.vehicle_group_id,
	public.products_ref(product) AS product,
	public.vehicle_groups_ref(vehicle_group) AS vehicle_group,
	binding.created_at,
	binding.updated_at
FROM public.product_vehicle_groups AS binding
JOIN public.products AS product
	ON product.id = binding.product_id
JOIN public.vehicle_groups AS vehicle_group
	ON vehicle_group.id = binding.vehicle_group_id;
