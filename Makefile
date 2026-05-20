.PHONY: help build run dev lint format migrate-up migrate-down docker-up docker-down docker-build docker-run docs-generate

help:	
	@echo "Usage: make <target>"
	@echo "Targets:"
	@echo "  build - Build the API"
	@echo "  run - Run the API"
	@echo "  dev - Run the API in development mode"
	@echo "  lint - Run the linter"
	@echo "  format - Format the code"
	@echo "  migrate-up - Run the migrations"
	@echo "  migrate-down - Rollback the migrations"

build:
	go build -o bin/api cmd/api/main.go

run:
	go run cmd/api/main.go

dev:
	go run cmd/api/main.go

lint: format
	golangci-lint run --fix

format:
	@gofmt -s -w .
	@"$(shell go env GOPATH)/bin/goimports" -w .

# Must match DB_NAME / docker POSTGRES_DB (not the default "postgres" database).
MIGRATE_DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable

migrate-up:
	migrate -path db/migrations -database "$(MIGRATE_DATABASE_URL)" up

migrate-down:
	migrate -path db/migrations -database "$(MIGRATE_DATABASE_URL)" down

docker-up:
	docker compose -f docker/docker-compose.yaml up -d

docker-down:
	docker compose -f docker/docker-compose.yaml down

docker-build:
	docker compose -f docker/docker-compose.yaml build

docker-run:
	docker compose -f docker/docker-compose.yaml run api

docs-generate:
	mkdir -p docs
	go run github.com/swaggo/swag/cmd/swag@v1.16.4 init -g cmd/api/main.go -d . -o docs --parseDependency --parseInternal --exclude .git,docs,docker,db