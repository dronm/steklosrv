--DROP FUNCTION glass_colors_ref(glass_colors)

CREATE OR REPLACE FUNCTION glass_colors_ref(glass_colors)
  RETURNS json AS
$$
	SELECT
		CASE WHEN $1 IS NULL THEN NULL
		ELSE
			json_build_object(
				'keys', json_build_object('id', $1.id),
				'descr', concat_ws(
					' — ',
					NULLIF(btrim($1.code), ''),
					NULLIF(btrim($1.name), '')
				)
			)
		END;
$$
  LANGUAGE sql VOLATILE COST 100;
