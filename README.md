# Trivialize

Trivialize application - a trivia/quiz management system.

## Project Structure

- `backend/` - Go backend (CURRENT)
- `frontend/` - SvelteKit frontend (CURRENT)

## Quick Start

### Prerequisites

- Go 1.22+
- Node.js 18+
- Docker (for the Postgres container)
- Air (for Go hot reloading, optional): `go install github.com/cosmtrek/air@latest`
- [sqlc](https://sqlc.dev/) (only needed if you change `backend/db/queries/` or
  `db/migrations/`): `brew install sqlc`

### One-command setup

From the repo root:

```bash
cd backend && cp .env.example .env
# Edit .env with your values (at minimum: TRIVIALIZE_COMPANY_ID, JWT_SECRET)
cd ..

make up-db                          # start Postgres, wait until healthy
SEED_DATA=true make reset-and-seed  # create schema and seed data (first time only)
make dev                            # backend + SvelteKit frontend, in parallel
```

Backend runs on `http://localhost:8080`. Frontend runs on `http://localhost:3002`.

### Running services individually

```bash
make backend         # Go backend only
make frontend  # SvelteKit frontend only
```

## Development Workflow

A root-level `Makefile` provides all common commands — run `make help` for the full list.

- `make dev` — start Postgres, backend, and SvelteKit frontend together
- `make up-db` / `make down` / `make clean` — manage the Postgres container (`clean` wipes the volume)
- `make migrate` — apply SQL migrations (`backend/db/migrations/`)
- `make generate` — regenerate sqlc query code after editing `db/queries/` or `db/migrations/`
- `make seed` — seed the database
- `make reset` / `make reset-and-seed` — drop and recreate the schema, optionally reseeding

## Environment Variables

### Backend (`backend/.env`)
- `DATABASE_DSN` - Required: Postgres connection string
- `TRIVIALIZE_COMPANY_ID` - Required: UUID for your company
- `JWT_SECRET` - Required: Secret for JWT signing
- `ADMIN_USER` / `ADMIN_PASS` - Required for seeding
- `GOOGLE_CLIENT_ID` / `GOOGLE_SECRET` / `GOOGLE_REDIRECT_URI` - Optional: For OAuth

### Frontend (`frontend/.env`)
- `GO_BACKEND_URL` - Backend API base URL (default: `http://localhost:8080`)

See `.env.example` files in each directory for full details.

## Notes

- The backend uses a dockerised PostgreSQL instance (see `docker-compose.yml`), queried via
  [sqlc](https://sqlc.dev/)-generated code — not an ORM.
- Schema lives in `backend/db/migrations/` (applied via `golang-migrate`), not an
  auto-migrate step.
- Migrations are handled via `make migrate` (not via HTTP endpoint).
