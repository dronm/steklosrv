SELECT
	p.id AS product_id,
	p.product_source_code AS agc_code,
	a.attrs #>> '{certificate,number}' AS certificate_number,
	a.attrs #>> '{certificate,src}' AS certificate_src,
	a.attrs #>> '{certificate,file_name}' AS certificate_file_name
FROM public.product_vehicle_groups AS binding
JOIN public.products AS p ON p.id = binding.product_id
JOIN public.products_agc AS a
	ON a.agc_code = p.product_source_code
WHERE binding.vehicle_group_id = 42 
	AND p.product_source = 'agc_catalogue'
	AND NULLIF(a.attrs #>> '{certificate,src}', '') IS NOT NULL;
