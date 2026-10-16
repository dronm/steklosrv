-- CSV columns: id,name,article_code,title,description. Codes are SKU fragments,
-- not lookup keys. Body references must use the preserved integer IDs.
BEGIN;

CREATE TEMP TABLE _vehicle_body_types_import (
	id integer PRIMARY KEY,
	name text NOT NULL,
	article_code text,
	title text,
	description text
) ON COMMIT DROP;

\copy _vehicle_body_types_import(id, name, article_code, title, description) FROM '/tmp/vehicle_body_types.csv' WITH (FORMAT csv, HEADER true);

UPDATE _vehicle_body_types_import
SET name = btrim(name),
	article_code = nullif(btrim(article_code), ''),
	title = nullif(btrim(title), ''),
	description = nullif(btrim(description), '');

DO $$
BEGIN
	IF EXISTS (SELECT 1 FROM _vehicle_body_types_import WHERE id < 1 OR name = '') THEN
		RAISE EXCEPTION 'CSV vehicle body types require positive IDs and nonempty names';
	END IF;

	IF EXISTS (
		SELECT 1 FROM _vehicle_body_types_import
		WHERE article_code IS NOT NULL
		GROUP BY article_code HAVING count(*) > 1
	) THEN
		RAISE EXCEPTION 'CSV contains duplicate vehicle body type article codes';
	END IF;

	IF EXISTS (
		SELECT 1 FROM _vehicle_body_types_import
		GROUP BY lower(name) HAVING count(*) > 1
	) THEN
		RAISE EXCEPTION 'CSV contains duplicate vehicle body type names by lower(name)';
	END IF;

	IF EXISTS (
		SELECT 1 FROM _vehicle_body_types_import AS i
		JOIN public.vehicle_body_types AS bt
			ON bt.article_code = i.article_code AND bt.id <> i.id
	) THEN
		RAISE EXCEPTION 'Some vehicle body types already have the same article_code with a different ID';
	END IF;

	IF EXISTS (
		SELECT 1 FROM _vehicle_body_types_import AS i
		JOIN public.vehicle_body_types AS bt
			ON lower(bt.name) = lower(i.name) AND bt.id <> i.id
	) THEN
		RAISE EXCEPTION 'Some vehicle body types already have the same lower(name) with a different ID';
	END IF;
END;
$$;

INSERT INTO public.vehicle_body_types (id, name, article_code, title, description)
SELECT id, name, article_code, title, description FROM _vehicle_body_types_import
ON CONFLICT (id) DO UPDATE SET
	name = EXCLUDED.name,
	article_code = EXCLUDED.article_code,
	title = EXCLUDED.title,
	description = EXCLUDED.description,
	updated_at = now();

SELECT setval(
	pg_get_serial_sequence('public.vehicle_body_types', 'id'),
	COALESCE((SELECT max(id) FROM public.vehicle_body_types), 1),
	EXISTS (SELECT 1 FROM public.vehicle_body_types)
);

COMMIT;
