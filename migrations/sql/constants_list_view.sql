	CREATE OR REPLACE VIEW constants_list_view AS
	
	SELECT *
	FROM const_doc_per_page_count_view
	UNION ALL
	
	SELECT *
	FROM const_grid_refresh_interval_view
	UNION ALL
	
	SELECT *
	FROM const_session_live_time_view
	UNION ALL
	
	SELECT *
	FROM const_email_view
	ORDER BY name;
	
	

