-include .env
export

MIGRATE_PATH := db/migrations
DATABASE_URL ?= postgres://postgres:postgres@localhost:5433/ewallet?sslmode=disable

.PHONY: run build test vet tidy sqlc mocks swagger migrate-up migrate-down docker-up docker-down

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./... -v

vet:
	go vet ./...

tidy:
	go mod tidy

sqlc:
	sqlc generate

mocks:
	mockery

swagger:
	swag init -g cmd/api/main.go -o docs

migrate-up:
	migrate -path $(MIGRATE_PATH) -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path $(MIGRATE_PATH) -database "$(DATABASE_URL)" down 1

docker-up:
	docker compose up -d

docker-down:
	docker compose down
