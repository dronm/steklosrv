BEGIN;

DROP VIEW IF EXISTS public.product_parse_current_issues;
DROP VIEW IF EXISTS public.product_parse_current_summary;
DROP VIEW IF EXISTS public.product_parse_results_list;

UPDATE public.product_parse_results
SET status = 'success'
WHERE status = 'skipped';

ALTER TABLE public.product_parse_results
	ALTER COLUMN status DROP DEFAULT;

ALTER TYPE public.product_parse_status
	RENAME TO product_parse_status_with_skipped;

CREATE TYPE public.product_parse_status AS ENUM (
	'success',
	'warning',
	'error'
);

ALTER TABLE public.product_parse_results
	ALTER COLUMN status TYPE public.product_parse_status
	USING status::text::public.product_parse_status,
	ALTER COLUMN status SET DEFAULT 'success'::public.product_parse_status;

DROP TYPE public.product_parse_status_with_skipped;

CREATE VIEW public.product_parse_results_list AS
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

CREATE VIEW public.product_parse_current_summary AS
SELECT
	result.id AS product_parse_result_id,
	result.product_source,
	result.product_source_code,
	result.product_id,
	result.status,
	result.parser_version,
	result.created_at AS parsed_at,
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
WHERE result.is_current
GROUP BY
	result.id,
	result.product_source,
	result.product_source_code,
	result.product_id,
	result.status,
	result.parser_version,
	result.created_at;

CREATE VIEW public.product_parse_current_issues AS
SELECT
	result.id AS product_parse_result_id,
	result.product_source,
	result.product_source_code,
	result.product_id,
	result.status,
	result.parser_version,
	result.created_at AS parsed_at,
	issue.id AS issue_id,
	issue.issue_key,
	issue.code,
	issue.severity,
	issue.blocking,
	issue.field_code,
	issue.related_field_codes,
	issue.message,
	issue.details,
	issue.state,
	issue.resolved_at,
	issue.resolution_note,
	issue.created_at AS issue_created_at
FROM public.product_parse_results AS result
JOIN public.product_parse_issues AS issue
	ON issue.product_parse_result_id = result.id
WHERE result.is_current
	AND issue.state = 'open';

COMMIT;
