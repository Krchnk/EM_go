.PHONY: up down build tidy swag lint

## Start all services (build if needed)
up:
	docker compose up --build

## Stop all services
down:
	docker compose down -v

## Build only the Docker image
build:
	docker compose build

## Fetch / update Go dependencies
tidy:
	go mod tidy

## Install swag and regenerate Swagger docs
swag:
	go install github.com/swaggo/swag/cmd/swag@latest
	swag init -g cmd/api/main.go -o docs

## Run locally (requires DB running separately)
run:
	go run ./cmd/api

## Shortcut: bring Postgres up without API, for local dev
db:
	docker compose up -d postgres
