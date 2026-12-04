export GOWORK=off

.PHONY: api config generate build build-linux-amd64 test schema
api:
	protoc -I ./api -I ./third_party --experimental_allow_proto3_optional --go_out=paths=source_relative:./api --go-grpc_out=paths=source_relative:./api --go-http_out=paths=source_relative:./api --openapi_out=fq_schema_naming=true,default_response=false:. ./api/gameuser/v1/gameuser.proto

config:
	protoc -I ./internal -I ./third_party --go_out=paths=source_relative:./internal ./internal/conf/conf.proto

generate:
	cd cmd/gameuser-service && wire

build:
	go build -o bin/gameuser-service ./cmd/gameuser-service

build-linux-amd64:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/gameuser-service-linux-amd64 ./cmd/gameuser-service

test:
	go test ./...

schema:
	python3 sql/generate_schema.py
