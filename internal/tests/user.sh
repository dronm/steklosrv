#list model
curl -i -X GET 'http://127.0.0.1:59000/api/users'
wrk -t4 -c100 -d30s http://127.0.0.1:59000/api/users

#detail
curl -i -X GET 'http://127.0.0.1:59000/api/users/1'

#create
curl -i \
	-X POST 'http://127.0.0.1:59000/api/users' \
	-H 'Content-Type: application/json' \
	-d '{"name":"TestUser", "role_id": "admin", "pwd":"1111"}'

#patch
curl -i \
	-X PATCH 'http://127.0.0.1:59000/api/users/7' \
	-H 'Content-Type: application/json' \
	-d '{"name":"TestUserPatched"}'


#delete
curl -i \
	-X DELETE 'http://127.0.0.1:59000/api/users/7' \
	-H 'Content-Type: application/json'


curl -i -X POST 'http://127.0.0.1:59000/api/users/login' \
	-H 'Content-Type: application/json' \
	-d '{"name":"admin", "pwd":"123456"}'


curl -b "_s=$SESSION_ID" 'http://127.0.0.1:59000/api/main-menus/for-user'

