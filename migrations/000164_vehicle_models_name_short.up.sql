BEGIN;

-- Optional manual short name; no format, length, or catalogue restriction.
ALTER TABLE public.vehicle_models
	ADD COLUMN name_short text;

COMMENT ON COLUMN public.vehicle_models.name_short IS
	'Editable short name for the vehicle model; NULL when no short name is assigned.';

-- Append the new field and raw reference keys to retain the existing view
-- signature, dependents, and grants while supporting the inline row editor.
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
		,t.name_short
		,t.popularity_type_id
		,t.vehicle_type_id
		
	FROM public.vehicle_models AS t
	LEFT JOIN popularity_types AS pop ON pop.id = t.popularity_type_id
	LEFT JOIN vehicle_brands AS br ON br.id = t.vehicle_brand_id
	LEFT JOIN vehicle_types AS vt ON vt.id = t.vehicle_type_id

	ORDER BY 
		t.name
	;


COMMIT;
