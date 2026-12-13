.PHONY: dev backend frontend site site-css site-serve up-db down clean ps migrate generate seed demo-reset reset reset-and-seed migrate-and-seed help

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
	$(MAKE) -j2 backend frontend

backend: ## Start the Go backend
	cd backend && $(BACKEND_CMD)

frontend: ## Start the SvelteKit frontend
	cd frontend && npm run dev

site: ## Start the promo site: Tailwind watcher plus a static server on :3003
	$(MAKE) -j2 site-css site-serve

site-css:
	cd site && npm run dev

site-serve:
	python3 -m http.server 3003 -d site/public

migrate: ## Run database migrations
	$(MAKE) -C backend migrate

generate: ## Regenerate sqlc query code (requires the sqlc CLI)
	$(MAKE) -C backend generate

seed: ## Seed the database
	$(MAKE) -C backend seed

demo-reset: ## Delete and reseed the shared demo company
	$(MAKE) -C backend demo-reset

reset: ## Reset the database
	$(MAKE) -C backend reset

reset-and-seed: ## Reset the database and seed
	$(MAKE) -C backend reset-and-seed

migrate-and-seed: ## Run migrations and seed
	$(MAKE) -C backend migrate-and-seed
