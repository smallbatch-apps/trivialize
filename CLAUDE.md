# Project Context for AI Assistants

The project is Trivialize (note that this is the correct canon spelling, and any ise spelling is abberant and should be flagged). Trivialize is a Trivia management tool, specifically a tool for managing "trivia nights" or "quiz nights". It has tools for managing both the trivia itself (questions and answers) as well as the events, creating "nights", series, etc. Near future tools include more "on the night" functionality such as creation of slide decks for display, and even shared scoring tools.

## Development Workflow

A root-level Makefile provides all common commands:

- `make dev` — start backend and SvelteKit frontend in parallel
- `make backend` — start the Go backend only (uses Air for hot-reload if available)
- `make frontend` — start the SvelteKit frontend only
- `make site` — start the static promo site on :3003 (run `npm install` in `site/` first)
- `make migrate` — run database migrations
- `make seed` — seed the database (admin, `DEV_USER` and demo accounts)
- `make demo-reset` — delete and reseed the shared demo company
- `make reset` — reset the database
- `make reset-and-seed` — reset and seed in one step
- `make migrate-and-seed` — migrate and seed in one step

## Active Directories
- `backend/` - Active Go backend (CURRENT)
- `frontend/` - Active SvelteKit frontend (CURRENT)
- `site/` - Static promo site: plain HTML in `site/public/`, Tailwind v4 via the CLI, no JavaScript

## Tech Stacks

### Frontend
* SvelteKit 3 (Svelte 5)
* Tailwind CSS 4

### Backend 
* Golang
* PostgreSQL (dockerised, see `docker-compose.yml`)
* sqlc (type-safe generated query code, see `db/queries/`, `db/sqlc/`)
* golang-migrate (SQL migrations, see `db/migrations/`)

Application is near exclusively REST.

The database connection is configured via `DATABASE_DSN` in `backend/.env`.

## Significant future changes

The backend has moved from GORM to sqlc for all data access. A replacement of the whole data access model with GraphQL is still possible.

The frontend has moved from Next.js to SvelteKit, and the backend and frontend now live together in a single monorepo (`smallbatch-apps/trivialize`).

## Dependencies
The biggest issue with this application has been bitrot. Anything you can do to facilitate keeping the dependencies up to date, not by freezing the versions but by actually updating the code accordingly, please do it. 

## Important Notes
- This is a personal "hobby" project. Code quality matters to me personally. Optimise quality and correctness.
- Minimise dependencies, but not at the cost of "outsourcing" functionality. Any *-as-a-Service tool will destroy this tool. I don't want to use WorkOS or Clerk or whatever.
- If working on tasks with checklist items, ensure that tasks are completed and confirmed BEFORE checking off the item.
