ALTER TYPE public.glass_property
	ADD VALUE IF NOT EXISTS 'solar_control' AFTER 'athermal';

COMMENT ON TYPE public.glass_property IS
	'Vehicle glass properties: athermal, determal/solar-control, acoustic, head-up display support, hydrophobic coating';
