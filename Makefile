.PHONY: dev backend frontend-svelte dev-svelte up-db down clean ps migrate generate seed reset reset-and-seed migrate-and-seed help

BACKEND_CMD := $(shell command -v air > /dev/null 2>&1 && echo "air" || echo "go run main.go")

help: ## Show this help message
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

up-db: ## Start the Postgres container and wait until healthy
	docker compose up -d postgres
	@until docker compose exec postgres pg_isready -U app -d trivialize > /dev/null 2>&1; do sleep 1; done

down: ## Stop all containers
	docker compose down

clean: ## Stop all containers and remove volumes (full data wipe)
	docker compose down -v

ps: ## Show container status
	docker compose ps

dev: up-db ## Start Postgres, backend, and SvelteKit frontend
	$(MAKE) -j2 backend frontend-svelte

backend: ## Start the Go backend
	cd trivialize-go && $(BACKEND_CMD)

frontend-svelte: ## Start the SvelteKit frontend
	cd frontend-sveltekit && npm run dev

dev-svelte: up-db ## Start Postgres, backend, and SvelteKit frontend
	$(MAKE) -j2 backend frontend-svelte

migrate: ## Run database migrations
	$(MAKE) -C trivialize-go migrate

generate: ## Regenerate sqlc query code (requires the sqlc CLI)
	$(MAKE) -C trivialize-go generate

seed: ## Seed the database
	$(MAKE) -C trivialize-go seed

reset: ## Reset the database
	$(MAKE) -C trivialize-go reset

reset-and-seed: ## Reset the database and seed
	$(MAKE) -C trivialize-go reset-and-seed

migrate-and-seed: ## Run migrations and seed
	$(MAKE) -C trivialize-go migrate-and-seed
