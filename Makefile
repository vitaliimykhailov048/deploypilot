BINARY := bin/deploypilot
PKG    := ./...

.PHONY: help build run test test-integration lint tidy fmt vet docker-build compose-up compose-down migrate

help:
	@grep -E '^[a-zA-Z_-]+:.*?##' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

build: ## build the binary
	go build -trimpath -o $(BINARY) ./cmd/deploypilot

run: ## run against local docker-compose db
	DATABASE_URL=postgres://deploypilot:deploypilot@localhost:5432/deploypilot?sslmode=disable \
	HTTP_ADDR=:8080 LOG_LEVEL=debug APP_ENV=dev ADMIN_TOKEN=dev-token \
	go run ./cmd/deploypilot

test: ## run unit tests
	go test -race -count=1 $(PKG)

test-integration: ## run integration tests (requires TEST_DATABASE_URL)
	go test -race -count=1 -tags=integration ./internal/repository/...

lint: ## run golangci-lint
	golangci-lint run

tidy: ## go mod tidy
	go mod tidy

fmt: ## gofmt -s -w
	gofmt -s -w .

vet:
	go vet $(PKG)

docker-build: ## build docker image
	docker build -t deploypilot:dev .

compose-up: ## start db + app via compose
	docker compose up -d --build

compose-down: ## stop compose stack
	docker compose down -v

migrate: ## apply migrations against local compose db
	docker compose exec -T db psql -U deploypilot -d deploypilot < migrations/0001_create_flags.up.sql
