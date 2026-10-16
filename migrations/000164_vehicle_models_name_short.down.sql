BEGIN;

-- No CASCADE: custom dependent views must be handled explicitly before rollback.
DROP VIEW public.vehicle_models_list;

-- VIEW: public.vehicle_models_list;

--DROP VIEW public.vehicle_models_list;

CREATE OR REPLACE VIEW public.vehicle_models_list AS
	SELECT
		t.id
		,vehicle_brands_ref(br) AS vehicle_brand
		,t.name
		,t.name_rus
		,t.default_name
		,t.name_variants
		,popularity_types_ref(pop) AS popularity_type
		,vehicle_types_ref(vt) AS vehicle_type
		,t.is_active
		,t.created_at
		,t.updated_at
		,t.vehicle_brand_id
		
	FROM public.vehicle_models AS t
	LEFT JOIN popularity_types AS pop ON pop.id = t.popularity_type_id
	LEFT JOIN vehicle_brands AS br ON br.id = t.vehicle_brand_id
	LEFT JOIN vehicle_types AS vt ON vt.id = t.vehicle_type_id

	ORDER BY 
		t.name
	;


ALTER TABLE public.vehicle_models
	DROP COLUMN name_short;

-- Recreating the view drops its ACL; restore the application's read access.
GRANT SELECT ON public.vehicle_models_list TO steklo;

COMMIT;
