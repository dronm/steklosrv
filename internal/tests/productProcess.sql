
--event for processing
SELECT pg_notify(
	'ProductAgc.Process'
	,json_build_object(
		'agc_code', '4034392'
	)::text
);
