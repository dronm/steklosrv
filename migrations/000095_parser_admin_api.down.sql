BEGIN;

DELETE FROM public.role_permissions
WHERE permission_code IN (
	'productParseResult.list',
	'productParseResult.detail',
	'productParseIssue.list',
	'productParseIssue.detail',
	'productParseIssue.update',
	'productParseCurrentSummary.list',
	'productParseCurrentSummary.detail',
	'productParseCurrentIssue.list',
	'productParseCurrentIssue.detail',
	'eurocodeFeatureRule.create',
	'eurocodeFeatureRule.list',
	'eurocodeFeatureRule.detail',
	'eurocodeFeatureRule.update',
	'eurocodeFeatureRule.delete'
);

DELETE FROM public.permissions
WHERE code IN (
	'productParseResult.list',
	'productParseResult.detail',
	'productParseIssue.list',
	'productParseIssue.detail',
	'productParseIssue.update',
	'productParseCurrentSummary.list',
	'productParseCurrentSummary.detail',
	'productParseCurrentIssue.list',
	'productParseCurrentIssue.detail',
	'eurocodeFeatureRule.create',
	'eurocodeFeatureRule.list',
	'eurocodeFeatureRule.detail',
	'eurocodeFeatureRule.update',
	'eurocodeFeatureRule.delete'
);

DROP VIEW IF EXISTS public.product_parse_results_list;

DROP TRIGGER IF EXISTS eurocode_feature_rules_set_updated_at_trigger
	ON public.eurocode_feature_rules;
DROP FUNCTION IF EXISTS public.eurocode_feature_rules_set_updated_at();

COMMIT;
