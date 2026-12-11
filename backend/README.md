# Trivialize Go Backend

Trivialize application backend written in Go.

## Quick Start

1. **Install dependencies:**
   ```bash
   go mod download
   ```

2. **Install Air (for hot reloading, optional):**
   ```bash
   go install github.com/cosmtrek/air@latest
   ```

3. **Set up environment:**
   ```bash
   cp .env.example .env
   # Edit .env with your values
   ```

4. **Start Postgres (from the repo root):**
   ```bash
   cd .. && make up-db
   ```

5. **Set up database:**
   ```bash
   # Reset and seed (first time)
   SEED_DATA=true make reset-and-seed

   # Or just migrate (if database exists)
   make migrate
   ```

6. **Start the server:**
   ```bash
   air
   # Or: go run main.go
   ```

The server will run on `http://localhost:8080`

## Available Commands

- `make migrate` - Apply SQL migrations (`db/migrations/`)
- `make generate` - Regenerate sqlc query code (`db/sqlc/`) after editing `db/queries/` or `db/migrations/` — requires the [sqlc](https://sqlc.dev/) CLI
- `make seed` - Seed the database (requires `SEED_DATA=true`)
- `make reset` - Drop and recreate the schema, then run migrations
- `make reset-and-seed` - Full reset with seeding (requires `SEED_DATA=true`)
- `make help` - Show all available commands

## Environment Variables

See `.env.example` for required environment variables.

**Required:**
- `DATABASE_DSN` - Postgres connection string
- `TRIVIALIZE_COMPANY_ID` - UUID for your company
- `JWT_SECRET` - Secret key for JWT token signing

**Optional:**
- `ADMIN_USER` / `ADMIN_PASS` - Admin credentials for seeding
- `GOOGLE_CLIENT_ID` / `GOOGLE_SECRET` / `GOOGLE_REDIRECT_URI` - For OAuth login
- `SEED_DATA` - Set to `true` to enable seeding

## Development

The project uses:
- **Go 1.22+**
- **[sqlc](https://sqlc.dev/)** for type-safe, generated database query code (`db/queries/` → `db/sqlc/`)
- **[golang-migrate](https://github.com/golang-migrate/migrate)** for SQL schema migrations (`db/migrations/`)
- **PostgreSQL** (dockerised — see root `docker-compose.yml`)
- **Chi** for HTTP routing
- **Air** for hot reloading during development
