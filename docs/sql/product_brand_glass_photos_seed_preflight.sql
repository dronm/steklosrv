-- Read-only diagnostic for the 15 workbook codes. Every exact_oem_matches must be >= 1.
-- One OEM record is selected, preferring triplex, then lowest ID.
-- Explicit workbook Lemson -> stored code SL; no name or alternate-class fallback.
WITH source(brand_code, product_brand_code, source_combinations) AS (
	VALUES
	('AGC', 'AGC', 15),
	('MGC', 'MGC', 36),
	('БОР', 'БОР', 4),
	('NG', 'NG', 5),
	('BGW', 'BGW', 3),
	('BSG', 'BSG', 36),
	('FYG', 'FYG', 36),
	('KDM', 'KDM', 4),
	('Lemson', 'SL', 4),
	('Pilkington', 'Pilkington', 36),
	('Sekurit', 'Sekurit', 36),
	('Sisecam', 'Sisecam', 36),
	('Splintex', 'Splintex', 36),
	('XYG', 'XYG', 36),
	('ОСС-кант', 'ОСС-кант', 4)
), resolved AS (
	SELECT DISTINCT ON (source.brand_code) source.brand_code, brand.id AS selected_product_brand_id
	FROM source
	JOIN public.product_brands AS brand ON source.product_brand_code = brand.code
	LEFT JOIN public.glass_manufacturing_types AS glass_type
		ON glass_type.code = brand.glass_manufacturing_type_code
	WHERE brand.product_class_code_main = 'OEM'
	ORDER BY source.brand_code,
		CASE WHEN lower(glass_type.name) = 'триплекс' THEN 0 ELSE 1 END,
		brand.id
)
SELECT
	source.brand_code,
	source.product_brand_code,
	source.source_combinations,
	count(brand.id) FILTER (WHERE brand.product_class_code_main = 'OEM') AS exact_oem_matches,
	resolved.selected_product_brand_id,
	COALESCE(jsonb_agg(jsonb_build_object(
		'id', brand.id,
		'code', brand.code,
		'name', brand.name,
		'product_class_code_main', brand.product_class_code_main,
		'glass_manufacturing_type_code', brand.glass_manufacturing_type_code
	) ORDER BY brand.id) FILTER (WHERE brand.id IS NOT NULL), '[]'::jsonb) AS exact_code_candidates
FROM source
LEFT JOIN public.product_brands AS brand ON brand.code = source.product_brand_code
LEFT JOIN resolved ON resolved.brand_code = source.brand_code
GROUP BY source.brand_code, source.product_brand_code, source.source_combinations, resolved.selected_product_brand_id
ORDER BY source.brand_code;
