BEGIN;

DROP VIEW public.vehicle_brands_list;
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

ALTER TABLE public.vehicle_brands
	DROP COLUMN name_short;

-- Dropping and recreating the view removes its ACL; restore the app's read access.
GRANT SELECT ON public.vehicle_brands_list TO steklo;

COMMIT;
