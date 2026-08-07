BEGIN;

-- Manual overrides and manual history
TRUNCATE TABLE
	product_field_overrides,
	product_feature_overrides,
	product_feature_parameter_overrides,
	product_eurocode_overrides,
	product_eurocode_history
RESTART IDENTITY;

-- Effective feature parameters will be reconstructed by parsing
DELETE FROM 
	product_feature_parameter_values WHERE source = 'manual';

-- Product -> vehicle group applicability and distribution history
TRUNCATE TABLE
	vehicle_group_product_distribution_variants,
	vehicle_group_product_distribution_bodies,
	vehicle_group_product_distributions
RESTART IDENTITY;

-- Alternative/manufacturer article collection
DELETE FROM product_brand_articles WHERE source = 'manual';

TRUNCATE TABLE 
	vehicle_group_variant_glass_summary_conditions
RESTART IDENTITY;

/*
TRUNCATE TABLE
	product_parser_stats,
	product_parse_issues,
	product_parse_results
RESTART IDENTITY;
*/

COMMIT;
