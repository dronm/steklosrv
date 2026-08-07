BEGIN;

DROP VIEW IF EXISTS public.product_parse_current_issues;
DROP VIEW IF EXISTS public.product_parse_current_summary;

ALTER TABLE public.product_parse_results
	ADD COLUMN error text;

UPDATE public.product_parse_results AS result
SET error = (
	SELECT parse_issue.message
	FROM public.product_parse_issues AS parse_issue
	WHERE parse_issue.product_parse_result_id = result.id
		AND parse_issue.severity = 'error'
	ORDER BY
		parse_issue.blocking DESC,
		parse_issue.id
	LIMIT 1
);

DROP TABLE IF EXISTS public.product_parse_issues;

ALTER TABLE public.product_parse_results
	DROP CONSTRAINT IF EXISTS product_parse_results_product_id_fkey,
	ADD CONSTRAINT product_parse_results_product_id_fkey
		FOREIGN KEY (product_id)
		REFERENCES public.products(id);

DROP INDEX IF EXISTS public.product_parse_results_current_source_uq;
DROP INDEX IF EXISTS public.product_parse_results_current_status_idx;
DROP INDEX IF EXISTS public.product_parse_results_product_current_idx;

ALTER TABLE public.product_parse_results
	DROP CONSTRAINT IF EXISTS product_parse_results_candidate_snapshot_check,
	DROP CONSTRAINT IF EXISTS product_parse_results_source_snapshot_check,
	DROP CONSTRAINT IF EXISTS product_parse_results_parser_version_check,
	DROP CONSTRAINT IF EXISTS product_parse_results_source_code_check,
	DROP COLUMN IF EXISTS candidate_snapshot,
	DROP COLUMN IF EXISTS source_snapshot,
	DROP COLUMN IF EXISTS parser_version,
	DROP COLUMN IF EXISTS is_current,
	DROP COLUMN IF EXISTS status;

DROP TYPE IF EXISTS product_parse_issue_state;
DROP TYPE IF EXISTS product_parse_issue_severity;
DROP TYPE IF EXISTS product_parse_status;

COMMIT;
