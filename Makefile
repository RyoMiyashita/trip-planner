.PHONY: up down migrate-up migrate-down generate-api generate-client dev-api dev-web setup

up: ## Start Docker containers
	docker compose up -d

down: ## Stop Docker containers
	docker compose down

migrate-up: ## Run database migrations
	cd apps/api && go run cmd/migrate/main.go up

migrate-down: ## Rollback database migrations
	cd apps/api && go run cmd/migrate/main.go down

generate-api: ## Generate API server code from OpenAPI spec
	cd apps/api && go run github.com/ogen-go/ogen/cmd/ogen@latest --target internal/ogen --clean ../../docs/api/openapi.yaml

generate-client: ## Generate API client code for frontend
	cd apps/web && npx orval

dev-api: ## Run API server in development mode
	cd apps/api && go run cmd/server/main.go

dev-web: ## Run web app in development mode
	cd apps/web && npm run dev

setup: up migrate-up ## Setup: start containers and run migrations

.DEFAULT_GOAL := help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'
