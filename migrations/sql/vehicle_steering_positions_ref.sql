
--DROP FUNCTION vehicle_steering_positions_ref(vehicle_steering_positions)

CREATE OR REPLACE FUNCTION vehicle_steering_positions_ref(vehicle_steering_positions)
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
	







