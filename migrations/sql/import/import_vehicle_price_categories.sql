BEGIN;

CREATE TEMP TABLE _vehicle_price_categories_import (
	id integer PRIMARY KEY,
	price_from numeric(15,2),
	price_to numeric(15,2)
);

\copy _vehicle_price_categories_import(id, price_from, price_to) FROM '/tmp/vehicle_price_categories.csv' WITH (FORMAT csv, HEADER true);

-- Check duplicates inside imported CSV that would violate:
-- UNIQUE (price_from, price_to)
--
-- PostgreSQL UNIQUE allows multiple NULL values, so this only checks rows
-- where both price_from and price_to are not NULL.
DO $$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM _vehicle_price_categories_import
		WHERE
			price_from IS NOT NULL
			AND price_to IS NOT NULL
		GROUP BY price_from, price_to
		HAVING COUNT(*) > 1
	) THEN
		RAISE EXCEPTION 'CSV contains duplicate vehicle price categories by price_from, price_to';
	END IF;
END $$;

-- Check possible conflict with existing unique index:
-- UNIQUE (price_from, price_to).
-- This prevents failure where the same price range already exists with another id.
DO $$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM _vehicle_price_categories_import AS i
		JOIN public.vehicle_price_categories AS vpc
			ON vpc.price_from = i.price_from
			AND vpc.price_to = i.price_to
			AND vpc.id <> i.id
		WHERE
			i.price_from IS NOT NULL
			AND i.price_to IS NOT NULL
	) THEN
		RAISE EXCEPTION 'Some vehicle_price_categories already exist with the same price_from, price_to, but different id';
	END IF;
END $$;

INSERT INTO public.vehicle_price_categories (
	id,
	price_from,
	price_to
)
SELECT
	id,
	price_from,
	price_to
FROM _vehicle_price_categories_import
ON CONFLICT (id) DO UPDATE SET
	price_from = EXCLUDED.price_from,
	price_to = EXCLUDED.price_to;

SELECT setval(
	pg_get_serial_sequence('public.vehicle_price_categories', 'id'),
	COALESCE((SELECT MAX(id) FROM public.vehicle_price_categories), 1),
	true
);

COMMIT;
