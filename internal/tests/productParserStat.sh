#list model
curl -i -X GET 'http://127.0.0.1:59000/api/product-parser-stats'
wrk -t4 -c100 -d30s http://127.0.0.1:59000/api/product-parser-stats

#detail
curl -i -X GET 'http://127.0.0.1:59000/api/product-parser-stats/1'

#create
curl -i \
	-X POST 'http://127.0.0.1:59000/api/product-parser-stats' \
	-H 'Content-Type: application/json' \
	-d '{"started_at": "2026-06-08T07:00:00", "finished_at": "2026-06-08T08:00:00", "parser_id":"AGC"}'

#patch
curl -i \
	-X PATCH 'http://127.0.0.1:59000/api/product-parser-stats/1181' \
	-H 'Content-Type: application/json' \
	-d '{"finished_at":"2026-06-08T08:30:00"}'


#delete
curl -i \
	-X DELETE 'http://127.0.0.1:59000/api/product-parser-stats/1181' \
	-H 'Content-Type: application/json'

