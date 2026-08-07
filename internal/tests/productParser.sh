#list model
curl -i -X GET 'http://127.0.0.1:59000/api/product-parsers'
wrk -t4 -c100 -d30s http://127.0.0.1:59000/api/product-parsers

#detail
curl -i -X GET 'http://127.0.0.1:59000/api/product-parsers/AGC'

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

#status
curl -i -X GET 'http://127.0.0.1:59000/api/product-parsers/AGC/status'

curl -i -X POST 'http://127.0.0.1:59000/api/product-parsers/AGC/stop'
