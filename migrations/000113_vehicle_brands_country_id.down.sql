BEGIN;

DROP VIEW IF EXISTS public.vehicle_brands_list;

ALTER TABLE public.vehicle_brands
	ADD COLUMN IF NOT EXISTS country_catalogue_item_code text;

UPDATE public.vehicle_brands AS brand
SET country_catalogue_item_code = catalogue_country.item_code
FROM public.countries AS country
JOIN public.catalogue_items AS catalogue_country
	ON catalogue_country.group_code = 'country'
	AND lower(btrim(catalogue_country.name)) = lower(btrim(country.name))
WHERE country.id = brand.country_id
	AND brand.country_catalogue_item_code IS NULL;

ALTER TABLE public.vehicle_brands
	ALTER COLUMN country_id DROP NOT NULL;

CREATE VIEW public.vehicle_brands_list AS
	SELECT
		t.id
		,t.name
		,t.name_rus
		,t.default_name
		,t.name_variants
		,NULL AS logo
		,popularity_types_ref(pop) AS popularity_types_ref
		,t.country_catalogue_item_code
		,coalesce((SELECT count(*) FROM vehicle_models AS md WHERE md.vehicle_brand_id = t.id), 0) AS model_count
		,t.is_active
		,t.created_at
		,t.updated_at
	FROM public.vehicle_brands AS t
	LEFT JOIN public.popularity_types AS pop ON pop.id = t.popularity_type_id
	ORDER BY pop.code DESC, t.name;

COMMIT;
