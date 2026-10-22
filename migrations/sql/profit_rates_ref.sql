CREATE OR REPLACE FUNCTION public.profit_rates_ref(public.profit_rates)
RETURNS json
LANGUAGE sql
IMMUTABLE
AS $$
	SELECT CASE
		WHEN ($1).id IS NULL THEN NULL
		ELSE json_build_object(
			'keys', json_build_object('id', ($1).id),
			'descr', ($1).name,
			'dataType', 'profit_rates'
		)
	END;
$$;
