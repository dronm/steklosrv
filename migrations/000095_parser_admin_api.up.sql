BEGIN;

CREATE OR REPLACE FUNCTION public.eurocode_feature_rules_set_updated_at()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
	NEW.updated_at = now();
	RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS eurocode_feature_rules_set_updated_at_trigger
	ON public.eurocode_feature_rules;

CREATE TRIGGER eurocode_feature_rules_set_updated_at_trigger
BEFORE UPDATE
ON public.eurocode_feature_rules
FOR EACH ROW
EXECUTE FUNCTION public.eurocode_feature_rules_set_updated_at();

CREATE OR REPLACE VIEW public.product_parse_results_list AS
SELECT
	result.id,
	result.product_source,
	result.product_source_code,
	result.product_id,
	result.status,
	result.is_current,
	result.parser_version,
	result.created_at,
	count(issue.id) FILTER (WHERE issue.state = 'open')::integer AS issue_count,
	count(issue.id) FILTER (
		WHERE issue.state = 'open'
			AND issue.severity = 'error'
	)::integer AS error_count,
	count(issue.id) FILTER (
		WHERE issue.state = 'open'
			AND issue.severity = 'warning'
	)::integer AS warning_count,
	COALESCE(
		bool_or(issue.blocking) FILTER (WHERE issue.state = 'open'),
		false
	) AS has_blocking_issues
FROM public.product_parse_results AS result
LEFT JOIN public.product_parse_issues AS issue
	ON issue.product_parse_result_id = result.id
GROUP BY
	result.id,
	result.product_source,
	result.product_source_code,
	result.product_id,
	result.status,
	result.is_current,
	result.parser_version,
	result.created_at;

INSERT INTO public.roles (id, name)
VALUES ('admin', 'Administrator')
ON CONFLICT (id) DO NOTHING;

WITH required(code, description) AS (
	VALUES
		('productParseResult.list', 'List product parse results'),
		('productParseResult.detail', 'View a product parse result'),

		('productParseIssue.list', 'List product parse issues'),
		('productParseIssue.detail', 'View a product parse issue'),
		('productParseIssue.update', 'Resolve or ignore a product parse issue'),

		('productParseCurrentSummary.list', 'List current product parse summaries'),
		('productParseCurrentSummary.detail', 'View a current product parse summary'),
		('productParseCurrentIssue.list', 'List current open product parse issues'),
		('productParseCurrentIssue.detail', 'View a current open product parse issue'),

		('eurocodeFeatureRule.create', 'Create Eurocode feature mappings'),
		('eurocodeFeatureRule.list', 'List Eurocode feature mappings'),
		('eurocodeFeatureRule.detail', 'View a Eurocode feature mapping'),
		('eurocodeFeatureRule.update', 'Update a Eurocode feature mapping'),
		('eurocodeFeatureRule.delete', 'Delete a Eurocode feature mapping')
)
INSERT INTO public.permissions (code, description)
SELECT
	required.code,
	required.description
FROM required
ON CONFLICT (code) DO UPDATE
SET description = EXCLUDED.description;

WITH required(permission_code) AS (
	VALUES
		('productParseResult.list'),
		('productParseResult.detail'),

		('productParseIssue.list'),
		('productParseIssue.detail'),
		('productParseIssue.update'),

		('productParseCurrentSummary.list'),
		('productParseCurrentSummary.detail'),
		('productParseCurrentIssue.list'),
		('productParseCurrentIssue.detail'),

		('eurocodeFeatureRule.create'),
		('eurocodeFeatureRule.list'),
		('eurocodeFeatureRule.detail'),
		('eurocodeFeatureRule.update'),
		('eurocodeFeatureRule.delete')
)
INSERT INTO public.role_permissions (role_id, permission_code)
SELECT
	'admin',
	required.permission_code
FROM required
ON CONFLICT DO NOTHING;

COMMIT;
