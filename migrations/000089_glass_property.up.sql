BEGIN;

	CREATE TYPE public.glass_property AS ENUM (
		'athermal',
		'acoustic',
		'hud',
		'hydrophobic'
	);

	COMMENT ON TYPE public.glass_property IS
		'Vehicle glass properties: athermal, acoustic, head-up display support, hydrophobic coating';

	ALTER TABLE products ADD COLUMN glass_property glass_property[] NOT NULL DEFAULT '{}';

COMMIT;
