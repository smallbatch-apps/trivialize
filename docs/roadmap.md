# Trivialize — Roadmap

Tracked migrations and enhancements. Each has its own doc with a detailed checklist.

## In Progress

- [PostgreSQL migration](postgres-migration.md) — replacing SQLite with a dockerised Postgres instance
- [SvelteKit port](sveltekit-port.md) — replacement of the Next.js frontend
- [Railway deployment](railway-deployment.md) — production hosting at `app.trivialize.me`

## Done

- [sqlc migration](sqlc-migration.md) — replaced GORM with sqlc for type-safe, generated query code
- [Monorepo](monorepo.md) — backend and frontend consolidated into `smallbatch-apps/trivialize`

## Speculative (~50/50)

- [GraphQL](graphql.md) — potential replacement of the REST data access layer
