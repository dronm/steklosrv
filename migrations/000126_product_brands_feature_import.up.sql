BEGIN;

ALTER TABLE public.product_brands
	ADD COLUMN feature integer;

ALTER TABLE public.product_brands
	DROP CONSTRAINT IF EXISTS product_brands_code_key;

ALTER TABLE public.product_brands
	ADD CONSTRAINT product_brands_code_glass_manufacturing_type_key
		UNIQUE NULLS NOT DISTINCT (code, glass_manufacturing_type_code),
	ADD CONSTRAINT product_brands_feature_check
		CHECK (feature BETWEEN 1 AND 4);

CREATE TEMP TABLE product_brand_import_000126 (
	source_order integer NOT NULL,
	code text NOT NULL,
	name text NOT NULL,
	country_name text NOT NULL,
	production_company text NOT NULL,
	production_country_name text NOT NULL,
	feature integer NOT NULL,
	glass_manufacturing_type_name text,
	product_class_code_main text NOT NULL,
	product_class_code_alt text
) ON COMMIT DROP;

INSERT INTO product_brand_import_000126 (
	source_order,
	code,
	name,
	country_name,
	production_company,
	production_country_name,
	feature,
	glass_manufacturing_type_name,
	product_class_code_main,
	product_class_code_alt
)
VALUES
	(1, 'AGC', 'AGC Automotive', 'Япония', 'AGC Automotive', 'Россия', 1, 'триплекс', 'OEM', 'ARG'),
	(2, 'AGC', 'AGC Automotive', 'Япония', 'AGC Automotive', 'Россия', 1, 'сталинит', 'OEM', 'ARG'),
	(3, 'БОР', 'БОР', 'Россия', 'AGC Automotive', 'Россия', 2, NULL, 'OEM', 'ARG'),
	(4, 'NG', 'NordGlass', 'Европа', 'AGC Automotive', 'Россия', 1, NULL, 'ARG', NULL),
	(5, 'Sekurit', 'Saint-Gobain Sekurit', 'Франция', 'Saint-Gobain', 'Франция', 1, NULL, 'OEM', 'ARG'),
	(6, 'Pilkington', 'Pilkington Glass', 'Великобритания', 'NSG Group', 'Великобритания', 1, NULL, 'OEM', 'ARG'),
	(7, 'KAC', 'KAC (Korea Autoglass Corporation)', 'Южная Корея', 'AGC Automotive', 'Южная Корея', 1, NULL, 'OEM', NULL),
	(8, 'Splintex', 'Splintex', 'Бельгия', 'AGC Automotive', 'Бельгия', 1, NULL, 'OEM', 'ARG'),
	(9, 'AP Tech', 'AP Tech (Asahi Pattern Technology)', 'Япония', 'AGC Automotive', 'Япония', 1, NULL, 'OEM', NULL),
	(10, 'Asahimas', 'Asahimas', 'Индонезия', 'AGC Automotive', 'Индонезия', 1, NULL, 'OEM', NULL),
	(11, 'Skoda', 'Skoda', 'Чехия', 'VAG', 'Чехия', 1, NULL, 'OEM', NULL),
	(12, 'FYG', 'Fuyao Glass', 'Китай', 'Fuyao Glass Industry Group', 'Россия', 3, NULL, 'OEM', 'ARG'),
	(13, 'ГАЗ', 'ГАЗ', 'Россия', 'AGC Automotive', 'Россия', 2, NULL, 'OEM', NULL),
	(14, 'Lada', 'Lada', 'Россия', 'AGC Automotive', 'Россия', 2, NULL, 'OEM', NULL),
	(15, 'УАЗ', 'УАЗ', 'Россия', 'AGC Automotive', 'Россия', 2, NULL, 'OEM', NULL),
	(16, 'Benson', 'Benson Lamishield', 'Китай', 'Dongguan Benson Automobile Glass Co.', 'Китай', 3, 'триплекс', 'OM', 'ANL'),
	(17, 'Benson', 'Benson Toughenlite', 'Китай', 'Dongguan Benson Automobile Glass Co.', 'Китай', 3, 'сталинит', 'OM', 'ANL'),
	(18, 'XYG', 'XYG Automotive Glass', 'Китай', 'Xinyi Automobile Glass', 'Китай', 3, NULL, 'OM', 'OEM'),
	(19, 'Temperlite', 'Temperlite', 'Япония', 'AGC Automotive', 'Япония', 1, 'сталинит', 'OEM', NULL),
	(20, 'Lamisafe', 'Lamisafe', 'Япония', 'AGC Automotive', 'Япония', 1, 'триплекс', 'OEM', NULL),
	(21, 'MGC', 'MGC Automotive', 'Россия', 'AGC Automotive', 'Россия', 1, NULL, 'OEM', 'ARG'),
	(22, 'BGW', 'BGW Automotive', 'Россия', 'AGC Automotive', 'Россия', 1, NULL, 'ARG', NULL),
	(23, 'Vitro', 'Vitro Automotive Glass', 'Мексика', 'Vitro S.A.B. de C.V.', 'США', 1, NULL, 'OEM', NULL),
	(24, 'PPG', 'Pittsburgh Plate Glass', 'США', 'Vitro S.A.B. de C.V.', 'США', 1, NULL, 'OEM', 'ARG'),
	(25, 'PGW', 'Pittsburgh Glass Works', 'США', 'Vitro S.A.B. de C.V.', 'США', 1, NULL, 'OEM', 'ARG'),
	(26, 'Carlex', 'Carlex', 'США', 'Carlex Glass America', 'США', 1, NULL, 'OEM', NULL),
	(27, 'Safevue', 'Shatterprufe', 'ЮАР', 'PG Group', 'ЮАР', 1, 'триплекс', 'ARG', NULL),
	(28, 'Armourplate', 'Shatterprufe', 'ЮАР', 'PG Group', 'ЮАР', 1, 'сталинит', 'ARG', NULL),
	(29, 'Sisecam', 'Sisecam', 'Турция', 'Şişecam Group', 'Турция', 1, NULL, 'OEM', 'ARG'),
	(30, 'Guardian', 'Guardian Automotive', 'США', 'Guardian Industries', 'США', 1, NULL, 'OEM', 'ARG'),
	(31, 'Glavista', 'Glavista', 'Испания', 'Guardian Industries', 'Испания', 1, NULL, 'OEM', 'ARG'),
	(32, 'КМК', 'KMK Glass', 'Россия', 'KMK-Glass', 'Россия', 4, NULL, 'ANL', NULL),
	(33, 'SL', 'Lemson', 'Россия', 'Стекло-Люкс', 'Россия', 4, NULL, 'ANL', NULL),
	(34, 'SAT', 'SAT', 'Россия', 'SibAutoTrade', 'Китай', 3, NULL, 'ANL', NULL),
	(35, 'KDM', 'KDM Glass', 'Россия', 'Автолидер', 'Россия', 4, NULL, 'ANL', NULL),
	(36, 'Borstek', 'Borstek', 'Россия', 'Борстек', 'Россия', 4, NULL, 'ANL', NULL),
	(37, 'ОСС-кант', 'ОСС-кант', 'Россия', 'ОСС-кант', 'Россия', 4, 'триплекс', 'ANL', NULL),
	(38, 'ОСС-кант', 'ОСС-кант', 'Россия', 'ОСС-кант', 'Россия', 4, 'сталинит', 'OEM', 'ARG'),
	(39, 'BSG', 'BSG (Best Safety Glass)', 'Китай', 'BSG Auto Glass Co.', 'Китай', 3, NULL, 'ANL', NULL),
	(40, 'StekloLux', 'StekloLux', 'Россия', 'Стекло-Люкс', 'Россия', 4, NULL, 'ANL', NULL),
	(41, 'Spektr', 'Spektr Glass', 'Россия', 'ТПК Спектр', 'Россия', 4, NULL, 'ANL', NULL),
	(42, 'Салават', 'Salavat Glass', 'Россия', 'Салаватстекло', 'Россия', 2, 'сталинит', 'OEM', 'ARG'),
	(43, 'Olimpia', 'Olimpia AutoGlass', 'Турция', 'Olimpia Oto Camlari Auto Glass', 'Турция', 1, 'триплекс', 'ARG', NULL),
	(44, 'Olimpia', 'Olimpia AutoGlass', 'Турция', 'Olimpia Oto Camlari Auto Glass', 'Турция', 1, 'сталинит', 'OEM', 'ARG'),
	(45, 'StarGlass', 'StarGlass', 'Испания', 'StarGlass', 'Испания', 1, NULL, 'ARG', NULL);

INSERT INTO public.countries (name)
SELECT DISTINCT source.country_name
FROM (
	SELECT country_name
	FROM product_brand_import_000126

	UNION ALL

	SELECT production_country_name
	FROM product_brand_import_000126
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
	FROM product_brand_import_000126

	UNION

	SELECT DISTINCT product_class_code_alt AS code
	FROM product_brand_import_000126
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
		FROM product_brand_import_000126 AS import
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

WITH resolved AS (
	SELECT
		import.code,
		import.name,
		(
			SELECT country.id
			FROM public.countries AS country
			WHERE lower(country.name) = lower(import.country_name)
			ORDER BY country.id
			LIMIT 1
		) AS country_id,
		import.production_company,
		(
			SELECT country.id
			FROM public.countries AS country
			WHERE lower(country.name) = lower(import.production_country_name)
			ORDER BY country.id
			LIMIT 1
		) AS production_country_id,
		import.feature,
		CASE
			WHEN import.glass_manufacturing_type_name IS NULL THEN NULL
			ELSE (
				SELECT glass_type.code
				FROM public.glass_manufacturing_types AS glass_type
				WHERE lower(glass_type.name) = lower(import.glass_manufacturing_type_name)
				ORDER BY glass_type.code
				LIMIT 1
			)
		END AS glass_manufacturing_type_code,
		import.product_class_code_main,
		import.product_class_code_alt
	FROM product_brand_import_000126 AS import
)
INSERT INTO public.product_brands (
	code,
	name,
	country_id,
	production_company,
	production_country_id,
	feature,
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
	resolved.feature,
	resolved.glass_manufacturing_type_code,
	resolved.product_class_code_main,
	resolved.product_class_code_alt
FROM resolved
ON CONFLICT ON CONSTRAINT product_brands_code_glass_manufacturing_type_key
DO UPDATE
SET
	name = EXCLUDED.name,
	country_id = EXCLUDED.country_id,
	production_company = EXCLUDED.production_company,
	production_country_id = EXCLUDED.production_country_id,
	feature = EXCLUDED.feature,
	product_class_code_main = EXCLUDED.product_class_code_main,
	product_class_code_alt = EXCLUDED.product_class_code_alt,
	updated_at = now();

DO $$
DECLARE
	incomplete_rows text;
BEGIN
	SELECT string_agg(
		format('%s/%s', brand.code, COALESCE(brand.glass_manufacturing_type_code, '-')),
		', '
		ORDER BY brand.code, brand.glass_manufacturing_type_code
	)
	INTO incomplete_rows
	FROM public.product_brands AS brand
	WHERE brand.feature IS NULL;

	IF incomplete_rows IS NOT NULL THEN
		RAISE EXCEPTION
			'Product brands are missing imported feature values: %',
			incomplete_rows;
	END IF;
END;
$$;

ALTER TABLE public.product_brands
	ALTER COLUMN feature SET NOT NULL;

COMMENT ON COLUMN public.product_brands.feature IS
	'Brand feature group imported from brands.xlsx; allowed values are 1 through 4';

-- The old schema kept one row per brand code. Rebind already parsed products
-- to the newly available glass-type-specific row where the product itself has
-- an exact manufacturing type. Rows without a typed brand variant are left as-is.
UPDATE public.products AS product
SET product_brand_id = target_brand.id
FROM public.product_brands AS current_brand
JOIN public.product_brands AS target_brand
	ON lower(target_brand.code) = lower(current_brand.code)
WHERE product.product_brand_id = current_brand.id
	AND target_brand.glass_manufacturing_type_code IS NOT DISTINCT FROM product.glass_manufacturing_type_code
	AND target_brand.id <> current_brand.id;

UPDATE public.products AS product
SET original_product_brand_id = target_brand.id
FROM public.product_brands AS current_brand
JOIN public.product_brands AS target_brand
	ON lower(target_brand.code) = lower(current_brand.code)
WHERE product.original_product_brand_id = current_brand.id
	AND target_brand.glass_manufacturing_type_code IS NOT DISTINCT FROM product.glass_manufacturing_type_code
	AND target_brand.id <> current_brand.id;

-- Keep product-brand article rows aligned with the product's effective typed
-- brand. Delete only rows that would duplicate an already existing target row.
DELETE FROM public.product_brand_articles AS article
USING public.products AS product,
	public.product_brands AS current_brand,
	public.product_brands AS target_brand
WHERE article.product_id = product.id
	AND article.product_brand_id = current_brand.id
	AND lower(target_brand.code) = lower(current_brand.code)
	AND target_brand.glass_manufacturing_type_code IS NOT DISTINCT FROM product.glass_manufacturing_type_code
	AND target_brand.id <> current_brand.id
	AND EXISTS (
		SELECT 1
		FROM public.product_brand_articles AS existing
		WHERE existing.product_id = article.product_id
			AND existing.product_brand_id = target_brand.id
			AND existing.article_num IS NOT DISTINCT FROM article.article_num
	);

UPDATE public.product_brand_articles AS article
SET product_brand_id = target_brand.id
FROM public.products AS product,
	public.product_brands AS current_brand,
	public.product_brands AS target_brand
WHERE article.product_id = product.id
	AND article.product_brand_id = current_brand.id
	AND lower(target_brand.code) = lower(current_brand.code)
	AND target_brand.glass_manufacturing_type_code IS NOT DISTINCT FROM product.glass_manufacturing_type_code
	AND target_brand.id <> current_brand.id;

CREATE OR REPLACE FUNCTION public.product_brands_ref(public.product_brands)
RETURNS json AS
$$
	SELECT
		CASE WHEN $1 IS NULL THEN NULL
		ELSE
			json_build_object(
				'keys', json_build_object('id', $1.id),
				'descr', concat_ws(
					' — ',
					COALESCE(
						NULLIF(btrim($1.name), ''),
						NULLIF(btrim($1.code), ''),
						$1.id::text
					),
					(
						SELECT NULLIF(btrim(glass_type.name), '')
						FROM public.glass_manufacturing_types AS glass_type
						WHERE glass_type.code = $1.glass_manufacturing_type_code
					)
				)
			)
		END;
$$
LANGUAGE sql VOLATILE COST 100;

COMMIT;
