BEGIN;

ALTER TABLE public.glass_features
	ADD COLUMN summary_section text NOT NULL DEFAULT 'option',
	ADD COLUMN summary_sort_order integer NOT NULL DEFAULT 1000;

ALTER TABLE public.glass_features
	ADD CONSTRAINT glass_features_summary_section_check CHECK (
		summary_section IN (
			'option',
			'camera',
			'heating',
			'steering',
			'property',
			'sunstrip'
		)
	),
	ADD CONSTRAINT glass_features_summary_sort_order_check CHECK (
		summary_sort_order > 0
	);

UPDATE public.glass_features AS glass_feature
SET
	summary_section = values_to_set.summary_section,
	summary_sort_order = values_to_set.summary_sort_order
FROM (
	VALUES
		-- Options and sensors.
		('light_sensor',          'option',    10),
		('rain_sensor',           'option',    20),
		('humidity_sensor',       'option',    30),
		('emergency_sensor',      'option',    40),
		('antenna',               'option',    50),
		('vin_window',            'option',    60),
		('silkscreen_windows',    'option',    70),
		('universal_mount',       'option',    80),
		('additional_equipment',  'option',    90),
		('encapsulation',         'option',   100),
		('era_glonass_antenna',   'option',   110),
		('gps_antenna',           'option',   120),
		('tv_antenna',            'option',   130),

		-- Cameras.
		('adas_camera',           'camera',   200),

		-- Heating.
		('camera_heat',           'heating',  300),
		('wiper_heat',            'heating',  310),
		('full_heat_wire',        'heating',  320),
		('full_heat_film',        'heating',  330),

		-- Steering position.
		('lhd',                   'steering', 400),
		('rhd',                   'steering', 410),

		-- Glass properties.
		('solar_control',         'property', 500),
		('athermal',              'property', 510),
		('acoustic',              'property', 520),
		('hud',                   'property', 530),

		-- Sun strip.
		('sunstrip',              'sunstrip', 600)
) AS values_to_set (
	code,
	summary_section,
	summary_sort_order
)
WHERE glass_feature.code = values_to_set.code;

CREATE INDEX glass_features_summary_order_idx
	ON public.glass_features (
		summary_sort_order,
		code
	);

COMMENT ON COLUMN public.glass_features.summary_section IS
	'Logical section used when building a product technical-data summary.';

COMMENT ON COLUMN public.glass_features.summary_sort_order IS
	'Global display order used when building a product technical-data summary.';

COMMIT;
