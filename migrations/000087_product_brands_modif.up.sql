BEGIN;

ALTER TABLE public.product_brands
	ADD COLUMN country_id integer REFERENCES public.countries(id),
	ADD COLUMN production_company text,
	ADD COLUMN production_country_id integer REFERENCES public.countries(id),
	ADD COLUMN glass_manufacturing_type_code text REFERENCES public.glass_manufacturing_types(code),
	ADD COLUMN product_class_code_main text REFERENCES public.product_classes(code),
	ADD COLUMN product_class_code_alt text REFERENCES public.product_classes(code),
	DROP COLUMN description
	;

CREATE TEMP TABLE product_brand_import_000087 (
	source_order integer NOT NULL,
	code text NOT NULL,
	name text NOT NULL,
	country_name text NOT NULL,
	production_company text NOT NULL,
	production_country_name text NOT NULL,
	glass_manufacturing_type_name text,
	product_class_code_main text NOT NULL,
	product_class_code_alt text
) ON COMMIT DROP;

INSERT INTO product_brand_import_000087 (
	source_order,
	code,
	name,
	country_name,
	production_company,
	production_country_name,
	glass_manufacturing_type_name,
	product_class_code_main,
	product_class_code_alt
)
VALUES
	(1, 'AGC', 'AGC Automotive', 'Япония', 'AGC Automotive', 'Россия', 'триплекс', 'OEM', 'ARG'),
	(2, 'БОР', 'БОР', 'Россия', 'AGC Automotive', 'Россия', NULL, 'OEM', 'ARG'),
	(3, 'NG', 'NordGlass', 'Европа', 'AGC Automotive', 'Россия', NULL, 'ARG', NULL),
	(4, 'Sekurit', 'Saint-Gobain Sekurit', 'Франция', 'Saint-Gobain', 'Франция', NULL, 'OEM', 'ARG'),
	(5, 'Pilkington', 'Pilkington Glass', 'Великобритания', 'NSG Group', 'Великобритания', NULL, 'OEM', 'ARG'),
	(6, 'KAC', 'KAC (Korea Autoglass Corporation)', 'Южная Корея', 'AGC Automotive', 'Южная Корея', NULL, 'OEM', NULL),
	(7, 'Splintex', 'Splintex', 'Бельгия', 'AGC Automotive', 'Бельгия', NULL, 'OEM', 'ARG'),
	(8, 'AP Tech', 'AP Tech (Asahi Pattern Technology)', 'Япония', 'AGC Automotive', 'Япония', NULL, 'OEM', NULL),
	(9, 'Asahimas', 'Asahimas', 'Индонезия', 'AGC Automotive', 'Индонезия', NULL, 'OEM', NULL),
	(10, 'Skoda', 'Skoda', 'Чехия', 'VAG', 'Чехия', NULL, 'OEM', NULL),
	(11, 'FYG', 'Fuyao Glass', 'Китай', 'Fuyao Glass Industry Group', 'Россия', NULL, 'OEM', 'ARG'),
	(12, 'ГАЗ', 'ГАЗ', 'Россия', 'AGC Automotive', 'Россия', NULL, 'OEM', NULL),
	(13, 'Lada', 'Lada', 'Россия', 'AGC Automotive', 'Россия', NULL, 'OEM', NULL),
	(14, 'УАЗ', 'УАЗ', 'Россия', 'AGC Automotive', 'Россия', NULL, 'OEM', NULL),
	(15, 'Benson', 'Benson Lamishield', 'Китай', 'Dongguan Benson Automobile Glass Co.', 'Китай', 'триплекс', 'OM', 'ANL'),
	(16, 'Benson', 'Benson Toughenlite', 'Китай', 'Dongguan Benson Automobile Glass Co.', 'Китай', 'сталинит', 'OM', 'ANL'),
	(17, 'XYG', 'XYG Automotive Glass', 'Китай', 'Xinyi Automobile Glass', 'Китай', NULL, 'OM', 'OEM'),
	(18, 'Temperlite', 'Temperlite', 'Япония', 'AGC Automotive', 'Япония', 'сталинит', 'OEM', NULL),
	(19, 'Lamisafe', 'Lamisafe', 'Япония', 'AGC Automotive', 'Япония', 'триплекс', 'OEM', NULL),
	(20, 'MGC', 'MGC Automotive', 'Россия', 'AGC Automotive', 'Россия', NULL, 'OEM', 'ARG'),
	(21, 'BGW', 'BGW Automotive', 'Россия', 'AGC Automotive', 'Россия', NULL, 'ARG', NULL),
	(22, 'Vitro', 'Vitro Automotive Glass', 'Мексика', 'Vitro S.A.B. de C.V.', 'США', NULL, 'OEM', NULL),
	(23, 'PPG', 'Pittsburgh Plate Glass', 'США', 'Vitro S.A.B. de C.V.', 'США', NULL, 'OEM', 'ARG'),
	(24, 'PGW', 'Pittsburgh Glass Works', 'США', 'Vitro S.A.B. de C.V.', 'США', NULL, 'OEM', 'ARG'),
	(25, 'Carlex', 'Carlex', 'США', 'Carlex Glass America', 'США', NULL, 'OEM', NULL),
	(26, 'Safevue', 'Shatterprufe', 'ЮАР', 'PG Group', 'ЮАР', 'триплекс', 'ARG', NULL),
	(27, 'Armourplate', 'Shatterprufe', 'ЮАР', 'PG Group', 'ЮАР', 'сталинит', 'ARG', NULL),
	(28, 'Sisecam', 'Sisecam', 'Турция', 'Şişecam Group', 'Турция', NULL, 'OEM', 'ARG'),
	(29, 'Guardian', 'Guardian', 'США', 'Guardian Industries', 'США', NULL, 'OEM', 'ARG'),
	(30, 'Glavista', 'Glavista', 'Испания', 'Guardian Industries', 'Испания', NULL, 'OEM', 'ARG'),
	(31, 'КМК', 'KMK Glass', 'Россия', 'KMK-Glass', 'Россия', NULL, 'ANL', NULL),
	(32, 'SL', 'Lemson', 'Россия', 'Стекло-Люкс', 'Россия', NULL, 'ANL', NULL),
	(33, 'SAT', 'SAT', 'Россия', 'SibAutoTrade', 'Китай', NULL, 'ANL', NULL),
	(34, 'KDM', 'KDM Glass', 'Россия', 'Автолидер', 'Россия', NULL, 'ANL', NULL),
	(35, 'Borstek', 'Borstek', 'Россия', 'Борстек', 'Россия', NULL, 'ANL', NULL),
	(36, 'ОСС-кант', 'ОСС-кант', 'Россия', 'ОСС-кант', 'Россия', 'триплекс', 'ANL', NULL),
	(37, 'ОСС-кант', 'ОСС-кант', 'Россия', 'ОСС-кант', 'Россия', 'сталинит', 'OEM', 'ARG'),
	(38, 'BSG', 'BSG (Best Safety Glass)', 'Китай', 'BSG Auto Glass Co.', 'Китай', NULL, 'ANL', NULL),
	(39, 'StekloLux', 'StekloLux', 'Россия', 'Стекло-Люкс', 'Россия', NULL, 'ANL', NULL),
	(40, 'Spektr', 'Spektr Glass', 'Россия', 'ТПК Спектр', 'Россия', NULL, 'ANL', NULL),
	(41, 'Салават', 'Salavat Glass', 'Россия', 'Салаватстекло', 'Россия', 'сталинит', 'OEM', 'ARG'),
	(42, 'Olimpia', 'Olimpia AutoGlass', 'Турция', 'Olimpia Oto Camlari Auto Glass', 'Турция', 'триплекс', 'ARG', NULL),
	(43, 'Olimpia', 'Olimpia AutoGlass', 'Турция', 'Olimpia Oto Camlari Auto Glass', 'Турция', 'сталинит', 'OEM', 'ARG'),
	(44, 'StarGlass', 'StarGlass', 'Испания', 'StarGlass', 'Испания', NULL, 'ARG', NULL);

INSERT INTO public.countries (name)
SELECT DISTINCT source.country_name
FROM (
	SELECT country_name
	FROM product_brand_import_000087

	UNION ALL

	SELECT production_country_name
	FROM product_brand_import_000087
) AS source
WHERE btrim(source.country_name) <> ''
ON CONFLICT DO NOTHING;

INSERT INTO public.product_classes (
	code,
	name
)
SELECT
	source.code,
	source.code
FROM (
	SELECT DISTINCT product_class_code_main AS code
	FROM product_brand_import_000087

	UNION

	SELECT DISTINCT product_class_code_alt AS code
	FROM product_brand_import_000087
	WHERE product_class_code_alt IS NOT NULL
) AS source
WHERE source.code IS NOT NULL
ON CONFLICT (code) DO NOTHING;

DO $$
DECLARE
	missing_values text;
BEGIN
	SELECT string_agg(source.name, ', ' ORDER BY source.name)
	INTO missing_values
	FROM (
		SELECT DISTINCT import.glass_manufacturing_type_name AS name
		FROM product_brand_import_000087 AS import
		WHERE import.glass_manufacturing_type_name IS NOT NULL
			AND NOT EXISTS (
				SELECT 1
				FROM public.glass_manufacturing_types AS glass_type
				WHERE lower(glass_type.name) = lower(import.glass_manufacturing_type_name)
			)
	) AS source;

	IF missing_values IS NOT NULL THEN
		RAISE EXCEPTION
			'Missing glass manufacturing types for product brand import: %',
			missing_values;
	END IF;
END;
$$;

WITH source AS (
	/*
	 * Some spreadsheet codes occur more than once because separate rows describe
	 * different glass variants. product_brands has one row per code, therefore
	 * the last spreadsheet occurrence is authoritative.
	 */
	SELECT DISTINCT ON (import.code)
		import.code,
		import.name,
		import.country_name,
		import.production_company,
		import.production_country_name,
		import.glass_manufacturing_type_name,
		import.product_class_code_main,
		import.product_class_code_alt
	FROM product_brand_import_000087 AS import
	ORDER BY
		import.code,
		import.source_order DESC
),
resolved AS (
	SELECT
		source.code,
		source.name,
		(
			SELECT country.id
			FROM public.countries AS country
			WHERE lower(country.name) = lower(source.country_name)
			ORDER BY country.id
			LIMIT 1
		) AS country_id,
		source.production_company,
		(
			SELECT country.id
			FROM public.countries AS country
			WHERE lower(country.name) = lower(source.production_country_name)
			ORDER BY country.id
			LIMIT 1
		) AS production_country_id,
		CASE
			WHEN source.glass_manufacturing_type_name IS NULL THEN NULL
			ELSE (
				SELECT glass_type.code
				FROM public.glass_manufacturing_types AS glass_type
				WHERE lower(glass_type.name) = lower(source.glass_manufacturing_type_name)
				ORDER BY glass_type.code
				LIMIT 1
			)
		END AS glass_manufacturing_type_code,
		source.product_class_code_main,
		source.product_class_code_alt
	FROM source
)
INSERT INTO public.product_brands (
	code,
	name,
	country_id,
	production_company,
	production_country_id,
	glass_manufacturing_type_code,
	product_class_code_main,
	product_class_code_alt
)
SELECT
	resolved.code,
	resolved.name,
	resolved.country_id,
	resolved.production_company,
	resolved.production_country_id,
	resolved.glass_manufacturing_type_code,
	resolved.product_class_code_main,
	resolved.product_class_code_alt
FROM resolved
ON CONFLICT (code) DO UPDATE
SET
	name = EXCLUDED.name,
	country_id = EXCLUDED.country_id,
	production_company = EXCLUDED.production_company,
	production_country_id = EXCLUDED.production_country_id,
	glass_manufacturing_type_code = EXCLUDED.glass_manufacturing_type_code,
	product_class_code_main = EXCLUDED.product_class_code_main,
	product_class_code_alt = EXCLUDED.product_class_code_alt,
	updated_at = now();

DO $$
DECLARE
	incomplete_codes text;
BEGIN
	SELECT string_agg(brand.code, ', ' ORDER BY brand.code)
	INTO incomplete_codes
	FROM public.product_brands AS brand
	WHERE brand.country_id IS NULL
		OR brand.production_company IS NULL
		OR brand.production_country_id IS NULL
		OR brand.product_class_code_main IS NULL;

	IF incomplete_codes IS NOT NULL THEN
		RAISE EXCEPTION
			'Product brands are missing required imported values: %',
			incomplete_codes;
	END IF;
END;
$$;

ALTER TABLE public.product_brands
	ALTER COLUMN country_id SET NOT NULL,
	ALTER COLUMN production_company SET NOT NULL,
	ALTER COLUMN production_country_id SET NOT NULL,
	ALTER COLUMN product_class_code_main SET NOT NULL;

COMMIT;
