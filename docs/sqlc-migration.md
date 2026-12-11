# sqlc Migration

Replaced GORM with [sqlc](https://sqlc.dev/) for type-safe, generated query code.

## Motivation

GORM's AutoMigrate and magic query building trades correctness for convenience. sqlc generates
compile-time-checked Go code from plain SQL, making queries explicit and eliminating a category
of runtime surprises.

This migration also became the vehicle for closing a pervasive multi-tenancy problem: most
GORM-era handlers either trusted a client-supplied `company_id`, had no company check at all, or
(`GetAccounts`) had a stray-quote SQL bug that silently broke the filter. Every entity now has
tenant scoping structural — the query itself requires `company_id`; there is no unscoped variant
to accidentally call. The exceptions are the identity-lookup queries used during login/OAuth
(`GetUserByEmail`, `FindAccountByProvider`, `GetUserByID`) — company isn't known yet at that
point, since resolving it is what those queries are for.

Originally split into two slices to keep the first pass small; the split was reverted after one
slice shipped, since running two ORMs and two migration systems side by side was net-more
complexity, not less. The whole backend moved to sqlc in one pass.

## Status: done

- Every table (`companies`, `tags`, `users`, `accounts`, `series`, `events`, `questions`,
  `answers`, `documents`, `question_tags`, `rounds`, `question_rounds`) is defined in SQL
  migrations under `db/migrations/` and queried via generated code in `db/sqlc/` (source:
  `db/queries/*.sql`, one file per entity).
- `Round` and `QuestionRound` gained a denormalized `company_id` column — their real path back to
  `company_id` was 2-3 joins deep and ambiguous (two different-length paths existed for
  `QuestionRound`), which is exactly the kind of ambiguity that caused the original tenancy bugs.
- `Tag` stays global (no company scoping, by design) but is still sqlc-managed, not GORM.
- `Slide` (models/slide.go, services/slide.go) was deleted outright — dead, broken scaffolding
  (unreachable, discarded its own query result, never persisted) rather than something worth
  porting or fixing in this pass.
- `gorm.io/gorm` and `gorm.io/driver/postgres` are gone from `go.mod` entirely. `cmd/migrate`/
  `cmd/reset` run only `migrations.RunSQL` (golang-migrate); GORM's `AutoMigrate` no longer
  exists anywhere in the codebase.
- `middleware/jwt.go`'s commented-out JWT validation was explicitly left out of scope — a
  separate, already-flagged security fix, not part of this migration.

## Checklist

- [x] Audit all GORM usages across models and routes
- [x] Write SQL schema files to replace AutoMigrate
- [x] Configure `sqlc.yaml`
- [x] Generate query code and replace GORM calls
- [x] Remove GORM dependency from `go.mod`
- [x] Update `make migrate` to use SQL files (via golang-migrate)
