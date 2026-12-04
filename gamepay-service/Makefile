export GOWORK=off

.PHONY: api config generate build build-linux-amd64 test schema
api:
	protoc -I ./api -I ./third_party --go_out=paths=source_relative:./api --go-grpc_out=paths=source_relative:./api --go-http_out=paths=source_relative:./api --openapi_out=fq_schema_naming=true,default_response=false:. ./api/gamepay/v1/gamepay.proto

config:
	protoc -I ./internal -I ./third_party --go_out=paths=source_relative:./internal ./internal/conf/conf.proto

generate:
	cd cmd/gamepay-service && wire

build:
	go build -o bin/gamepay-service ./cmd/gamepay-service

build-linux-amd64:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/gamepay-service-linux-amd64 ./cmd/gamepay-service

test:
	go test ./...

schema:
	python3 sql/generate_schema.py
