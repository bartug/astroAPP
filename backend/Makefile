.PHONY: build run test migrate-up migrate-down docker-up docker-down lint

APP_NAME=stellara
BUILD_DIR=./bin

build:
	CGO_ENABLED=1 go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/api

run:
	go run ./cmd/api

worker:
	go run ./cmd/api worker

test:
	go test ./... -v -race

lint:
	golangci-lint run

migrate-up:
	migrate -path ./migrations -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSL_MODE)" up

migrate-down:
	migrate -path ./migrations -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSL_MODE)" down 1

docker-up:
	docker compose up -d

docker-down:
	docker compose down

seed:
	go run ./scripts/seed.go
