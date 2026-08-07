-- Function: public.products_agc_process()

 --DROP FUNCTION public.products_agc_process();

CREATE OR REPLACE FUNCTION public.products_agc_process()
  RETURNS trigger AS
$BODY$
BEGIN
	--search
	IF TG_WHEN='BEFORE' and
	(
		TG_OP='INSERT'
		OR coalesce(NEW.attrs::text,'') <> coalesce(OLD.attrs::text,'')
	)
	THEN
		NEW.search_column = to_tsvector('russian', 
			NEW.agc_code ||' '||
			coalesce(NEW.attrs->>'name' || ' ') || 
			coalesce(NEW.attrs->>'euro_code' || ' ') || 
			coalesce(NEW.attrs->>'oes_code' || ' ') || 
			coalesce(NEW.attrs->>'status' || ' ') || 
			coalesce(NEW.attrs->>'color' || ' ') || 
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
					  WHEN jsonb_typeof(NEW.attrs->'vehicles') = 'array' THEN NEW.attrs->'vehicles'
					  ELSE '[]'::jsonb
					END
				) AS vehicle ) ||' ',
			'') ||
			coalesce(
				(SELECT string_agg(option_text, ' ')
				FROM jsonb_array_elements_text(
					CASE 
					  WHEN jsonb_typeof(NEW.attrs->'options') = 'array' THEN NEW.attrs->'options'
					  ELSE '[]'::jsonb
					END
				) AS option_text) || ' ',
			'')
		);

		NEW.processed = FALSE;
		--event for processing
		PERFORM pg_notify(
			'ProductAgc.Process'
			,json_build_object(
				'agc_code', NEW.agc_code
			)::text
		);

	END IF;	

	RETURN NEW;
END;
$BODY$
  LANGUAGE plpgsql VOLATILE
  COST 100;

