BEGIN;

-- Backfill the canonical countries reference from the deprecated catalogue code.
UPDATE public.vehicle_brands AS brand
SET country_id = country.id
FROM public.catalogue_items AS catalogue_country
JOIN public.countries AS country
	ON lower(btrim(country.name)) = lower(btrim(catalogue_country.name))
WHERE brand.country_id IS NULL
	AND catalogue_country.group_code = 'country'
	AND catalogue_country.item_code = brand.country_catalogue_item_code;

DO $$
DECLARE
	unresolved_brands text;
BEGIN
	SELECT string_agg(
		format('%s (%s, catalogue code: %s)', brand.id, brand.name, coalesce(brand.country_catalogue_item_code, 'NULL')),
		', '
		ORDER BY brand.id
	)
	INTO unresolved_brands
	FROM public.vehicle_brands AS brand
	WHERE brand.country_id IS NULL;

	IF unresolved_brands IS NOT NULL THEN
		RAISE EXCEPTION 'Cannot replace vehicle_brands.country_catalogue_item_code: country_id is unresolved for %', unresolved_brands
			USING HINT = 'Assign vehicle_brands.country_id or add a matching country catalogue item before rerunning the migration.';
	END IF;
END $$;

DROP VIEW IF EXISTS public.vehicle_brands_list;

ALTER TABLE public.vehicle_brands
	ALTER COLUMN country_id SET NOT NULL,
	DROP COLUMN IF EXISTS country_catalogue_item_code;

CREATE VIEW public.vehicle_brands_list AS
	SELECT
		t.id
		,t.name
		,t.name_rus
		,t.default_name
		,t.name_variants
		,NULL AS logo
		,popularity_types_ref(pop) AS popularity_types_ref
		,t.country_id
		,countries_ref(country) AS countries_ref
		,coalesce((SELECT count(*) FROM vehicle_models AS md WHERE md.vehicle_brand_id = t.id), 0) AS model_count
		,t.is_active
		,t.created_at
		,t.updated_at
	FROM public.vehicle_brands AS t
	LEFT JOIN public.popularity_types AS pop ON pop.id = t.popularity_type_id
	JOIN public.countries AS country ON country.id = t.country_id
	ORDER BY pop.code DESC, t.name;

COMMENT ON COLUMN public.vehicle_brands.country_id IS
	'Canonical country reference for the vehicle brand. Replaces the deprecated country_catalogue_item_code field.';

COMMIT;
