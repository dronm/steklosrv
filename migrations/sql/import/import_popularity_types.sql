BEGIN;

CREATE TEMP TABLE _popularity_types_import (
	id integer PRIMARY KEY,
	code integer NOT NULL,
	name text NOT NULL,
	item_count integer
);

\copy _popularity_types_import(id, code, name, item_count) FROM '/tmp/popularity_types.csv' WITH (FORMAT csv, HEADER true);

INSERT INTO public.popularity_types (
	id,
	code,
	name,
	item_count
)
SELECT
	id,
	code,
	name,
	item_count
FROM _popularity_types_import
ON CONFLICT (id) DO UPDATE SET
	code = EXCLUDED.code,
	name = EXCLUDED.name,
	item_count = EXCLUDED.item_count;

SELECT setval(
	pg_get_serial_sequence('public.popularity_types', 'id'),
	COALESCE((SELECT MAX(id) FROM public.popularity_types), 1),
	true
);

COMMIT;
