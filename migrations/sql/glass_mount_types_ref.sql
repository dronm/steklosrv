
--DROP FUNCTION glass_mount_types_ref(glass_mount_types)

CREATE OR REPLACE FUNCTION glass_mount_types_ref(glass_mount_types)
  RETURNS json AS
$$
	SELECT 
		CASE WHEN $1 IS NULL THEN NULL
		ELSE
			json_build_object(
				'keys', json_build_object('code', $1.code),
				'descr', COALESCE(
					NULLIF(btrim($1.name), ''),
					NULLIF(btrim($1.code), '')
				)
			)
		END IF;
$$
  LANGUAGE sql VOLATILE COST 100;
	






