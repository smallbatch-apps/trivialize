# PostgreSQL Migration

Replacing the SQLite file-based database with a dockerised PostgreSQL instance.
Postgres runs in Docker; the API and frontend continue to run locally.

## Checklist

### Infrastructure
- [x] Add Postgres service to `docker-compose.yml`
- [x] Add `up-db`, `down`, `clean`, `ps` targets to root `Makefile`
- [x] Update `make dev` to start Postgres before services

### Backend
- [x] Swap `gorm.io/driver/sqlite` for `gorm.io/driver/postgres` in `database/database.go`
- [x] Read `DATABASE_DSN` from environment instead of hard-coded file path
- [x] Remove SQLite dependencies from `go.mod` / `go.sum`
- [x] Add `DATABASE_DSN` to `trivialize-go/.env.example`
- [x] Update `trivialize-go/.env` with local DSN

### Cleanup
- [x] Delete `trivialize-go/database/api.db`
- [x] Update `CLAUDE.md` to reflect PostgreSQL as current database

### Verification
- [x] `make up-db` — Postgres container starts and passes healthcheck
- [x] `make migrate` — AutoMigrate runs cleanly against Postgres
- [x] `make dev` — backend connects and serves requests
- [x] `make clean` followed by `make up-db && make migrate` — clean rebuild works
