# Monorepo

Consolidating `trivialize-go` and `frontend-sveltekit` into a single unified repository
(`smallbatch-apps/trivialize`). The old `trivialize-go` and `trivialize-next` repos keep their
history; the monorepo starts fresh.

## Motivation

The current structure is two separate projects sitting in a parent directory. A proper monorepo
would unify dependency management, CI, and tooling.

## Checklist

- [x] Choose monorepo tooling (Turborepo, Nx, plain workspaces, or none) — none; root Makefile
- [x] Decide on directory structure (`apps/api`, `apps/web`, `packages/` etc.) — kept `trivialize-go/` and `frontend-sveltekit/`
- [x] Migrate backend and frontend into new structure
- [x] Update `Makefile` targets to reflect new paths
- [x] Update `CLAUDE.md`
