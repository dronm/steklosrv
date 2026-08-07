BEGIN;

CREATE TEMP TABLE _vehicle_types_import (
	id integer PRIMARY KEY,
	name text NOT NULL,
	code integer NOT NULL
);

\copy _vehicle_types_import(id, name, code) FROM '/tmp/vehicle_types.csv' WITH (FORMAT csv, HEADER true);

INSERT INTO public.vehicle_types (
	id,
	name,
	code
)
SELECT
	id,
	name,
	code
FROM _vehicle_types_import
ON CONFLICT (id) DO UPDATE SET
	name = EXCLUDED.name,
	code = EXCLUDED.code;

SELECT setval(
	pg_get_serial_sequence('public.vehicle_types', 'id'),
	COALESCE((SELECT MAX(id) FROM public.vehicle_types), 1),
	true
);

COMMIT;
