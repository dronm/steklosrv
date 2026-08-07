BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'vehicleGroupGlass.context',
	'vehicleGroupGlass.productList',
	'vehicleGroupGlass.distribute',
	'vehicleGroupProductDistribution.list',
	'vehicleGroupProductDistribution.detail'
);

DELETE FROM public.permissions
WHERE code IN (
	'vehicleGroupGlass.context',
	'vehicleGroupGlass.productList',
	'vehicleGroupGlass.distribute',
	'vehicleGroupProductDistribution.list',
	'vehicleGroupProductDistribution.detail'
);

INSERT INTO public.permissions (code, description)
VALUES
	('productVehicleGroup.create', 'Create product vehicle group'),
	('productVehicleGroup.update', 'Update product vehicle group')
ON CONFLICT (code) DO UPDATE
SET description = EXCLUDED.description;

INSERT INTO public.role_permissions (role_id, permission_code)
VALUES
	('admin', 'productVehicleGroup.create'),
	('admin', 'productVehicleGroup.update')
ON CONFLICT DO NOTHING;

DROP VIEW IF EXISTS public.vehicle_group_product_distributions_list;
DROP VIEW IF EXISTS public.vehicle_group_glass_products_list;

DROP INDEX IF EXISTS public.vehicle_groups_eurocode_prefix_idx;
DROP INDEX IF EXISTS public.products_eurocode_prefix_idx;
DROP INDEX IF EXISTS public.product_vehicle_groups_group_line_idx;
DROP INDEX IF EXISTS public.product_vehicle_groups_product_group_uq;

DROP TRIGGER IF EXISTS product_vehicle_group_distribution_validate
	ON public.product_vehicle_groups;
DROP FUNCTION IF EXISTS public.product_vehicle_group_distribution_validate();

DROP VIEW IF EXISTS public.product_vehicle_groups_list;

ALTER TABLE public.product_vehicle_groups
	DROP CONSTRAINT IF EXISTS product_vehicle_groups_distribution_id_fkey,
	DROP COLUMN IF EXISTS distribution_id;

-- The previous schema required line_num to be unique for each product across
-- all vehicle groups. Bindings created by this migration use group-local line
-- numbers, so normalize them before restoring the legacy index.
WITH renumbered AS (
	SELECT
		id,
		(
			row_number() OVER (
				PARTITION BY product_id
				ORDER BY vehicle_group_id, line_num, id
			)
		)::integer AS new_line_num
	FROM public.product_vehicle_groups
)
UPDATE public.product_vehicle_groups AS binding
SET line_num = renumbered.new_line_num
FROM renumbered
WHERE binding.id = renumbered.id;

CREATE UNIQUE INDEX IF NOT EXISTS product_vehicle_groups_product_id_idx
	ON public.product_vehicle_groups USING btree (product_id, line_num);

CREATE VIEW public.product_vehicle_groups_list AS
SELECT
	binding.id,
	binding.product_id,
	binding.line_num,
	public.products_ref(product) AS product,
	public.vehicle_groups_ref(vehicle_group) AS vehicle_group,
	binding.created_at,
	binding.updated_at
FROM public.product_vehicle_groups AS binding
LEFT JOIN public.products AS product
	ON product.id = binding.product_id
LEFT JOIN public.vehicle_groups AS vehicle_group
	ON vehicle_group.id = binding.vehicle_group_id
ORDER BY binding.line_num;

DROP TRIGGER IF EXISTS vehicle_group_product_distribution_body_validate
	ON public.vehicle_group_product_distribution_bodies;
DROP TRIGGER IF EXISTS vehicle_group_product_distribution_variant_validate
	ON public.vehicle_group_product_distribution_variants;
DROP FUNCTION IF EXISTS public.vehicle_group_product_distribution_body_validate();
DROP FUNCTION IF EXISTS public.vehicle_group_product_distribution_variant_validate();

DROP TABLE IF EXISTS public.vehicle_group_product_distribution_bodies;
DROP TABLE IF EXISTS public.vehicle_group_product_distribution_variants;
DROP TABLE IF EXISTS public.vehicle_group_product_distributions;

COMMIT;
