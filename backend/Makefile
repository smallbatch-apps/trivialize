.PHONY: migrate generate seed demo-reset reset reset-and-seed help

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

migrate: ## Run database migrations
	@echo "Running database migrations..."
	@go run cmd/migrate/main.go

generate: ## Regenerate sqlc query code from db/queries and db/migrations (requires the sqlc CLI)
	@echo "Running sqlc generate..."
	@sqlc generate

seed: ## Seed the database (requires SEED_DATA=true)
	@echo "Seeding database..."
	@go run cmd/seed/main.go

demo-reset: ## Delete and reseed the shared demo company
	@echo "Resetting the demo..."
	@go run cmd/demo-reset/main.go

reset: ## Drop schema and run migrations (full reset; use root `make clean` to wipe the volume)
	@echo "Resetting database..."
	@go run cmd/reset/main.go

reset-and-seed: reset ## Reset database, run migrations, and seed (requires SEED_DATA=true)
	@echo "Seeding database..."
	@SEED_DATA=true go run cmd/seed/main.go

migrate-and-seed: ## Run migrations and seed (requires SEED_DATA=true)
	@echo "Running migrations..."
	@go run cmd/migrate/main.go
	@echo "Seeding database..."
	@SEED_DATA=true go run cmd/seed/main.go
