BEGIN;

-- Short names are optional: brands outside this mapping keep NULL and may be
-- edited later. The existing brand catalogue and its country ownership remain intact.
ALTER TABLE public.vehicle_brands
	ADD COLUMN name_short varchar(16);

COMMENT ON COLUMN public.vehicle_brands.name_short IS
	'Editable short name for the vehicle brand; NULL when no short name is assigned.';

CREATE TEMP TABLE vehicle_brand_short_name_seed (
	name text PRIMARY KEY,
	name_short varchar(16) NOT NULL UNIQUE
) ON COMMIT DROP;

-- All 86 mappings supplied by the catalogue owner, including Audi = NSU,
-- Volkswagen = VAG, Great Wall = GWM and the separate GWM = GWP entry.
INSERT INTO vehicle_brand_short_name_seed(name, name_short)
VALUES
	('BMW', 'BMW'),
	('Audi', 'NSU'),
	('Bentley', 'BEN'),
	('Cupra', 'CPR'),
	('Lamborghini', 'LAM'),
	('MAN', 'MAN'),
	('Porsche', 'POR'),
	('Skoda', 'SKD'),
	('Seat', 'SEA'),
	('Dacia', 'DCA'),
	('Scania', 'SCA'),
	('Volkswagen', 'VAG'),
	('Ford', 'FMC'),
	('Lincoln', 'LCN'),
	('Chevrolet', 'CHV'),
	('Buick', 'BUI'),
	('Cadillac', 'CAD'),
	('GMC', 'GMC'),
	('Hummer', 'HUM'),
	('Toyota', 'TMC'),
	('Lexus', 'LXS'),
	('Daihatsu', 'DAI'),
	('Scion', 'SCN'),
	('Crown', 'CWN'),
	('Century', 'CEN'),
	('Hino', 'HNM'),
	('Honda', 'HMC'),
	('Acura', 'ACU'),
	('Nissan', 'NSN'),
	('Infiniti', 'INF'),
	('Datsun', 'DAT'),
	('UD Trucks / Nissan Diesel', 'UDT'),
	('Subaru', 'SUB'),
	('Mitsubishi', 'MMC'),
	('Mazda', 'MZM'),
	('Suzuki', 'SZK'),
	('Isuzu', 'ISZ'),
	('Mercedes-Benz', 'DMB'),
	('Maybach', 'MAY'),
	('Citroën', 'CTR'),
	('DS Automobiles', 'DSA'),
	('Peugeot', 'PSA'),
	('Renault', 'RNO'),
	('Alpine', 'ALP'),
	('Volvo', 'ABV'),
	('Dodge', 'DGE'),
	('Chrysler', 'CHR'),
	('Jeep', 'GPW'),
	('Ram', 'RAM'),
	('Fiat', 'FCA'),
	('Lancia', 'LAN'),
	('Alfa Romeo', 'ALF'),
	('Opel', 'OPC'),
	('Kia', 'KIA'),
	('Hyundai', 'HYU'),
	('Daewoo', 'DAE'),
	('SsangYong', 'KGM'),
	('Land Rover', 'LRJ'),
	('Jaguar', 'JLR'),
	('Tesla', 'TSL'),
	('GAZ', 'GAZ'),
	('Lada (VAZ)', 'VAZ'),
	('UAZ', 'UAZ'),
	('ZIL', 'ZIL'),
	('Ural', 'URL'),
	('Changan', 'CSN'),
	('Chery', 'CHY'),
	('Exeed', 'EXE'),
	('FAW', 'FAW'),
	('Geely', 'GEL'),
	('Haval', 'HVL'),
	('Great Wall', 'GWM'),
	('Tank', 'TNK'),
	('Wey', 'WEY'),
	('ORA', 'ORA'),
	('GWM', 'GWP'),
	('Jaecoo', 'JCO'),
	('Jetour', 'JTR'),
	('Kaiyi', 'COW'),
	('Li Auto', 'LIV'),
	('Moskvich', 'MOC'),
	('Omoda', 'OMD'),
	('Volga', 'WLG'),
	('Zeekr', 'ZKR'),
	('Voyah', 'VYH'),
	('Tenet', 'TNT');

-- Normalize spelling only; do not use fuzzy matching or create unknown brands.
CREATE OR REPLACE FUNCTION pg_temp.vehicle_brand_short_name_key(value text)
RETURNS text
LANGUAGE sql
IMMUTABLE
AS $$
	SELECT regexp_replace(
		lower(translate(COALESCE(value, ''), 'ЁёËëÏïÉéÈèÖöÜüÄäŠš', 'ЕеEeIiEeEeOoUuAaSs')),
		'[^a-z0-9а-я]+', '', 'g'
	);
$$;

CREATE TEMP TABLE vehicle_brand_short_name_alias (
	name text REFERENCES vehicle_brand_short_name_seed(name),
	alias text NOT NULL
) ON COMMIT DROP;

INSERT INTO vehicle_brand_short_name_alias(name, alias)
VALUES
	('BMW', 'БМВ'),
	('Audi', 'Ауди'),
	('Skoda', 'Шкода'),
	('Volkswagen', 'VW'),
	('Volkswagen', 'Фольксваген'),
	('Ford', 'Форд'),
	('Chevrolet', 'Шевроле'),
	('Toyota', 'Тойота'),
	('Lexus', 'Лексус'),
	('Daihatsu', 'Дайхатсу'),
	('Honda', 'Хонда'),
	('Nissan', 'Ниссан'),
	('Infiniti', 'Инфинити'),
	('UD Trucks / Nissan Diesel', 'UD Trucks'),
	('UD Trucks / Nissan Diesel', 'Nissan Diesel'),
	('Subaru', 'Субару'),
	('Mitsubishi', 'Митсубиси'),
	('Mazda', 'Мазда'),
	('Mercedes-Benz', 'Mercedes'),
	('Mercedes-Benz', 'Мерседес-Бенц'),
	('DS Automobiles', 'DS'),
	('Renault', 'Рено'),
	('Volvo', 'Вольво'),
	('Dodge', 'Додж'),
	('Jeep', 'Джип'),
	('Ram', 'Рам'),
	('Opel', 'Опель'),
	('Kia', 'Киа'),
	('Hyundai', 'Хёндай'),
	('Daewoo', 'Дэу'),
	('SsangYong', 'KGM'),
	('Land Rover', 'Ленд Ровер'),
	('Jaguar', 'Ягуар'),
	('Tesla', 'Тесла'),
	('GAZ', 'ГАЗ'),
	('Lada (VAZ)', 'Lada'),
	('Lada (VAZ)', 'VAZ'),
	('Lada (VAZ)', 'Лада'),
	('Lada (VAZ)', 'ВАЗ'),
	('Lada (VAZ)', 'Лада (ВАЗ)'),
	('UAZ', 'УАЗ'),
	('ZIL', 'ЗИЛ'),
	('Ural', 'Урал'),
	('Changan', 'Чанган'),
	('Chery', 'Чери'),
	('Exeed', 'Эксид'),
	('FAW', 'ФАВ'),
	('Geely', 'Джили'),
	('Haval', 'Хавал'),
	('Tank', 'Танк'),
	('Jaecoo', 'Джаку'),
	('Jetour', 'Джетур'),
	('Kaiyi', 'Каи'),
	('Li Auto', 'Лисян'),
	('Moskvich', 'Москвич'),
	('Omoda', 'Омода'),
	('Volga', 'Волга'),
	('Zeekr', 'Зикр');

CREATE TEMP TABLE vehicle_brand_short_name_match ON COMMIT DROP AS
WITH names AS (
	SELECT name, name AS alias, 0 AS priority
	FROM vehicle_brand_short_name_seed
	UNION ALL
	SELECT name, alias, 2 AS priority
	FROM vehicle_brand_short_name_alias
), candidates AS (
	SELECT DISTINCT
		brand.id,
		names.name,
		CASE
			WHEN pg_temp.vehicle_brand_short_name_key(brand.name) = pg_temp.vehicle_brand_short_name_key(names.alias)
				THEN names.priority
			WHEN pg_temp.vehicle_brand_short_name_key(brand.name_rus) = pg_temp.vehicle_brand_short_name_key(names.alias)
				THEN names.priority + 1
			ELSE names.priority + 4
		END AS priority
	FROM public.vehicle_brands AS brand
	JOIN names ON
		pg_temp.vehicle_brand_short_name_key(brand.name) = pg_temp.vehicle_brand_short_name_key(names.alias)
		OR pg_temp.vehicle_brand_short_name_key(brand.name_rus) = pg_temp.vehicle_brand_short_name_key(names.alias)
		OR pg_temp.vehicle_brand_short_name_key(brand.name_variants) = pg_temp.vehicle_brand_short_name_key(names.alias)
		OR EXISTS (
			SELECT 1
			FROM regexp_split_to_table(COALESCE(brand.name_variants, ''), E'[,;\\n/|]+') AS variant(value)
			WHERE pg_temp.vehicle_brand_short_name_key(variant.value) = pg_temp.vehicle_brand_short_name_key(names.alias)
		)
), best AS (
	SELECT id, min(priority) AS priority
	FROM candidates
	GROUP BY id
)
SELECT DISTINCT candidate.id, candidate.name
FROM candidates AS candidate
JOIN best ON best.id = candidate.id AND best.priority = candidate.priority;

DO $$
DECLARE
	ambiguous text;
	missing text;
BEGIN
	SELECT string_agg(brand.name, ', ' ORDER BY brand.name)
	INTO ambiguous
	FROM public.vehicle_brands AS brand
	JOIN (
		SELECT id
		FROM vehicle_brand_short_name_match
		GROUP BY id
		HAVING count(*) > 1
	) AS conflicts ON conflicts.id = brand.id;
	IF ambiguous IS NOT NULL THEN
		RAISE EXCEPTION 'Vehicle brand short-name seed has ambiguous aliases for: %', ambiguous
			USING HINT = 'Correct name_variants so each brand matches one short-name mapping.';
	END IF;

	SELECT string_agg(seed.name, ', ' ORDER BY seed.name)
	INTO missing
	FROM vehicle_brand_short_name_seed AS seed
	WHERE NOT EXISTS (
		SELECT 1 FROM vehicle_brand_short_name_match AS matched WHERE matched.name = seed.name
	);
	IF missing IS NOT NULL THEN
		RAISE NOTICE 'Short names were not seeded for absent vehicle brands: %', missing;
	END IF;
END;
$$;

UPDATE public.vehicle_brands AS brand
SET name_short = seed.name_short, updated_at = now()
FROM vehicle_brand_short_name_match AS matched
JOIN vehicle_brand_short_name_seed AS seed ON seed.name = matched.name
WHERE brand.id = matched.id;

-- New projection columns are appended to preserve the existing view signature.
CREATE OR REPLACE VIEW public.vehicle_brands_list AS
	SELECT
		t.id
		,t.name
		,t.name_rus
		,t.default_name
		,t.name_variants
		,NULL AS logo
		,popularity_types_ref(pop) AS popularity_types_ref
		,t.country_id
		,countries_ref(country) AS countries_ref
		,coalesce((SELECT count(*) FROM vehicle_models AS md WHERE md.vehicle_brand_id = t.id), 0) AS model_count
		,t.is_active
		,t.created_at
		,t.updated_at
		,t.name_short
		,t.popularity_type_id
	FROM public.vehicle_brands AS t
	LEFT JOIN public.popularity_types AS pop ON pop.id = t.popularity_type_id
	LEFT JOIN public.countries AS country ON country.id = t.country_id
	ORDER BY pop.code DESC, t.name;

COMMIT;
