BEGIN;

/*
 * Add glass features represented by the opts workbook.
 *
 * Existing semantic overlaps intentionally reuse the current codes, for example:
 * rain_sensor, light_sensor, humidity_sensor, vin_window, adas_camera,
 * camera_heat, wiper_heat, full_heat_wire, full_heat_film and antenna.
 *
 * ON CONFLICT DO NOTHING preserves the existing, more detailed dictionary values
 * and makes the migration safe to run when some or all rows already exist.
 *
 * Workbook rows describing a dependent value rather than a feature are not added
 * here: sensor shape, mounting type, connector type, moulding type, camera count,
 * camera-window shape and camera calibration type. Those values should be stored
 * in separate dictionaries/attributes.
 */
WITH source (
	code,
	name_short,
	name,
	description
) AS (
	VALUES
		(
			'silkscreen_windows',
			'окна в шёлке',
			'окна в шелкографии',
			'наличие окон в шелкографии под датчики или камеры'
		),
		(
			'rain_sensor',
			'ДД',
			'датчик дождя',
			'наличие окна в шелкографии под датчик дождя'
		),
		(
			'light_sensor',
			'ДС',
			'датчик света',
			'наличие окна в шелкографии под датчик света'
		),
		(
			'humidity_sensor',
			'ДЗ',
			'датчик запотевания / влажности',
			'наличие датчика влажности на стекле'
		),
		(
			'vin_window',
			'VIN',
			'окно под VIN-номер',
			'наличие окна под VIN-номер'
		),
		(
			'universal_mount',
			'крепёж',
			'универсальное крепление',
			'наличие универсального крепления'
		),
		(
			'additional_equipment',
			'доп. обор-ие',
			'дополнительное оборудование',
			'наличие дополнительного оборудования'
		),
		(
			'encapsulation',
			'капсуляция',
			'капсулированный молдинг',
			'наличие капсулированного молдинга'
		),
		(
			'adas_camera',
			'камера',
			'камера (-ы) ассистентов',
			'наличие окон в шелкографии под камеру или камеры'
		),
		(
			'camera_heat',
			'ОК',
			'обогрев камеры ассистентов',
			'наличие обогрева камеры ассистентов'
		),
		(
			'wiper_heat',
			'ОЩ',
			'обогрев зоны покоя щёток стеклоочистителей',
			'наличие обогрева щёток стеклоочистителей'
		),
		(
			'full_heat_wire',
			'ПО',
			'полный обогрев всего стекла нитевый',
			'наличие полного нитевого обогрева стекла'
		),
		(
			'full_heat_film',
			'ОП',
			'полный обогрев всего стекла плёночный',
			'наличие полного плёночного обогрева стекла'
		),
		(
			'antenna',
			'антенна',
			'салонная антенна',
			'наличие интегрированной радиоантенны'
		),
		(
			'era_glonass_antenna',
			'ЭРА',
			'антенна ЭРА-ГЛОНАСС',
			'наличие антенны системы экстренной помощи ЭРА-ГЛОНАСС'
		),
		(
			'gps_antenna',
			'GPS',
			'GPS-антенна',
			'наличие интегрированной GPS-антенны'
		),
		(
			'tv_antenna',
			'TV',
			'TV-антенна',
			'наличие интегрированной телевизионной антенны'
		)
)
INSERT INTO public.glass_features (
	code,
	name_short,
	name,
	description
)
SELECT
	source.code,
	source.name_short,
	source.name,
	source.description
FROM source
ON CONFLICT (code) DO NOTHING;

COMMIT;
