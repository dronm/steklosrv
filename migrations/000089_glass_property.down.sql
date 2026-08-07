BEGIN;

	ALTER TABLE products DROP COLUMN glass_property;

	DROP TYPE public.glass_property;

COMMIT;

