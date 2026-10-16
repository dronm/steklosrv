-- VIEW: public.vehicle_brands_list

--DROP VIEW public.vehicle_brands_list;

CREATE OR REPLACE VIEW public.vehicle_brands_list AS
	SELECT
		t.id
		,t.name
		,t.name_rus
		,t.default_name
		,t.name_variants

		/*
		,(SELECT
			jsonb_agg(
				att.content_info || jsonb_build_object('dataBase64',encode(att.content_data, 'base64'))
			)
		FROM attachments att
		WHERE att.ref->>'dataType' = 'vehicle_brands' AND (att.ref->'keys'->>'id')::int = t.id
		)*/
		,NULL AS logo

		,popularity_types_ref(pop) AS popularity_types_ref
		,t.country_id
		,countries_ref(country) AS countries_ref
		,coalesce((SELECT count(*) FROM vehicle_models AS md WHERE md.vehicle_brand_id = t.id), 0) AS model_count
		,t.is_active
		,t.created_at
		,t.updated_at
		,t.name_short
		,t.popularity_type_id

	FROM public.vehicle_brands AS t
	LEFT JOIN popularity_types AS pop ON pop.id = t.popularity_type_id
	LEFT JOIN countries AS country ON country.id = t.country_id
	ORDER BY pop.code DESC, t.name
	;
