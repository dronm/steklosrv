-- VIEW: public.products_agc_list

-- DROP VIEW public.products_agc_list;

CREATE OR REPLACE VIEW public.products_agc_list AS
	SELECT
		t.agc_code
		,t.attrs->>'name' AS name
		,t.updated_at
		,t.attrs->'image' AS images
		,t.search_column
		,t.is_new
		,t.processed
		,t.active
		,t.attrs->>'euro_code' AS eurocode
		,t.attrs->>'status' AS catalogue_status
		,parse_summary.product_parse_result_id
		,parse_summary.product_id
		,parse_summary.status AS parse_status
		,parse_summary.parser_version
		,parse_summary.parsed_at
		,COALESCE(parse_summary.issue_count, 0) AS parse_issue_count
		,COALESCE(parse_summary.error_count, 0) AS parse_error_count
		,COALESCE(parse_summary.warning_count, 0) AS parse_warning_count
		,COALESCE(parse_summary.has_blocking_issues, false) AS parse_has_blocking_issues
		,issue_summary.parse_issue_summary
		,COALESCE(issue_summary.parse_issues, '[]'::jsonb) AS parse_issues
	FROM public.products_agc AS t
	LEFT JOIN public.product_parse_current_summary AS parse_summary
		ON parse_summary.product_source = 'agc_catalogue'::public.product_sources
		AND parse_summary.product_source_code = t.agc_code
	LEFT JOIN LATERAL (
		SELECT
			string_agg(
				issue.message,
				E'\n'
				ORDER BY
					issue.blocking DESC,
					issue.severity DESC,
					issue.created_at,
					issue.id
			) AS parse_issue_summary
			,jsonb_agg(
				jsonb_build_object(
					'id', issue.id,
					'issue_key', issue.issue_key,
					'code', issue.code,
					'severity', issue.severity,
					'blocking', issue.blocking,
					'field_code', issue.field_code,
					'message', issue.message
				)
				ORDER BY
					issue.blocking DESC,
					issue.severity DESC,
					issue.created_at,
					issue.id
			) AS parse_issues
		FROM public.product_parse_issues AS issue
		WHERE issue.product_parse_result_id = parse_summary.product_parse_result_id
			AND issue.state = 'open'::public.product_parse_issue_state
	) AS issue_summary ON true
	ORDER BY t.agc_code
	;
