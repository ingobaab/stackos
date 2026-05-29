.PHONY: help build run test sqlc openapi tidy migrate

BINARY := bin/stackos
MAIN   := ./cmd/server

help:
	@echo "Targets: build run test sqlc openapi tidy"

build:
	go build -o $(BINARY) $(MAIN)

run: build
	STACKOS_DATA_DIR=$${STACKOS_DATA_DIR:-./.data} STACKOS_BIND=$${STACKOS_BIND:-:8080} ./$(BINARY)

test:
	go test ./...

sqlc:
	sqlc generate

openapi:
	/root/go/bin/oapi-codegen -config api/oapi-codegen.yaml api/openapi.yaml

tidy:
	go mod tidy

migrate:
	@echo "Migrations run automatically on server start"

docker-build:
	docker build -t stackos-backend:dev .
