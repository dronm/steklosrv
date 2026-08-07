update
products_agc
set

		search_column = to_tsvector('russian', 
			agc_code ||' '||
			coalesce(attrs->>'name' || ' ') || 
			coalesce(attrs->>'euro_code' || ' ') || 
			coalesce(attrs->>'oes_code' || ' ') || 
			coalesce(attrs->>'status' || ' ') || 
			coalesce(attrs->>'color' || ' ') || 
			coalesce(
			  (SELECT string_agg(
					   CONCAT_WS(' ',
						 vehicle->>'brand',
						 vehicle->>'model',
						 vehicle->>'year_body_type'
					   ), ' '
					 )
			  FROM jsonb_array_elements(
				CASE 
				  WHEN jsonb_typeof(attrs->'vehicles') = 'array' THEN attrs->'vehicles'
				  ELSE '[]'::jsonb
				END
				) AS vehicle) ||' ',
			'') ||
			coalesce(
				(SELECT string_agg(option_text, ' ')
				FROM jsonb_array_elements_text(
					CASE 
					  WHEN jsonb_typeof(attrs->'options') = 'array' THEN attrs->'options'
					  ELSE '[]'::jsonb
					END
					) AS option_text) || ' ',
			'')
		)
