#list model
curl -i -X GET 'http://127.0.0.1:59000/api/product-agc'
wrk -t4 -c100 -d30s http://127.0.0.1:59000/api/product-agc

#detail
curl -i -X GET 'http://127.0.0.1:59000/api/product-agc/4026046'

#create
curl -i \
	-X POST 'http://127.0.0.1:59000/api/product-parsers' \
	-H 'Content-Type: application/json' \
	-d '{"id":"TestParser", "schedule": {"start_interval_sec":0, "start_interval_fix_time":""}}'

#patch
curl -i \
	-X PATCH 'http://127.0.0.1:59000/api/product-parsers/TestParser' \
	-H 'Content-Type: application/json' \
	-d '{"id":"TestParserPatched"}'


#delete
curl -i \
	-X DELETE 'http://127.0.0.1:59000/api/product-parsers/TestParserPatched' \
	-H 'Content-Type: application/json'

