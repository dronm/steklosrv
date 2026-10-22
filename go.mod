module github.com/dronm/steklomarket

go 1.25.0

tool github.com/dronm/codegen/cmd/codegen

replace github.com/dronm/webapp => /home/andrey/go/webapp

replace github.com/dronm/ds/v4 => /home/andrey/go/ds/v4

replace github.com/dronm/session => /home/andrey/go/session

replace github.com/dronm/modelbind => /home/andrey/go/modelbind

replace github.com/dronm/codegen => /home/andrey/go/codegen

require (
	github.com/PuerkitoBio/goquery v1.12.0
	github.com/dronm/ds/v4 v4.0.0-20260612024620-1d1425e7a834
	github.com/dronm/modelbind v0.0.0-20260523000716-b9d041d5fc56
	github.com/dronm/session v0.0.0-20251220011348-444cd0bd6dad
	github.com/dronm/webapp v0.0.0-00010101000000-000000000000
	github.com/gosimple/slug v1.15.0
	github.com/jackc/pgx/v5 v5.10.0
	github.com/mssola/user_agent v0.6.0
	github.com/redis/go-redis/v9 v9.17.2
	golang.org/x/net v0.52.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/andybalholm/cascadia v1.3.3 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	github.com/dronm/codegen v0.1.0 // indirect
	github.com/gorilla/websocket v1.5.3 // indirect
	github.com/gosimple/unidecode v1.0.1 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	golang.org/x/sync v0.20.0 // indirect
	golang.org/x/text v0.35.0 // indirect
)
