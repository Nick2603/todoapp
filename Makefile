.PHONY: help build run test clean env-up env-down env-cleanup migrate-up migrate-down migrate-create deploy

include .env
export

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the todoapp binary
	go build -o bin/todoapp ./cmd/todoapp

run: ## Run the todoapp locally
	go run ./cmd/todoapp

test: ## Run tests
	go test ./... -v

clean: ## Clean build artifacts
	rm -rf bin/

# --- Environment ---

env-up: ## Start PostgreSQL + run migrations
	docker compose up -d

env-down: ## Stop PostgreSQL
	docker compose down

env-cleanup: ## Stop PostgreSQL and remove volumes
	docker compose down -v

# --- Migrations ---

migrate-up: ## Run all pending migrations
	docker compose run --rm migrate \
		-path=/migrations \
		-database=$(DATABASE_URL_DOCKER) \
		up

migrate-down: ## Rollback the last migration
	docker compose run --rm migrate \
		-path=/migrations \
		-database=$(DATABASE_URL_DOCKER) \
		down 1

migrate-create: ## Create a new migration (usage: make migrate-create name=create_foo)
	docker run --rm -v $(shell pwd)/migrations:/migrations migrate/migrate:latest \
		create -ext sql -dir /migrations -seq $(name)

# --- Deploy ---

deploy: ## Build and run with docker compose (production)
	docker compose -f docker-compose.prod.yml up --build -d

deploy-down: ## Stop production deployment
	docker compose -f docker-compose.prod.yml down
