# Trivialize — SvelteKit Frontend

Admin UI for Trivialize, built with SvelteKit (SSR), Tailwind CSS, and the Go REST API.

## Setup

```bash
cd frontend-sveltekit
npm install
cp .env.example .env
npm run dev
```

Runs on **http://localhost:3002**

## Environment

| Variable | Description |
|---|---|
| `GO_BACKEND_URL` | Go API base URL (default `http://localhost:8080`) |

## Stack

- SvelteKit 2 + Svelte 5
- Tailwind CSS 4
- Server-side data loading (`+page.server.ts`)
- JWT auth via httpOnly cookie (mirrors Next.js proxy pattern, but server-native)

## Routes

| Route | Description |
|---|---|
| `/login` | Email/password sign-in |
| `/questions` | Question bank (master-detail) |
| `/events` | Stub — Phase 2 |
| `/auth/callback/[provider]` | OAuth callback (Google) |

## Development

From repo root:

```bash
make dev-svelte   # Postgres + Go backend + SvelteKit
```

Or separately:

```bash
make up-db && make backend
cd frontend-sveltekit && npm run dev
```

## Design note

Visual design is based on the admin question-bank brief and [`logov1.svg`](../logov1.svg). If you have Claude Design exports, save them to `design/` for reference when refining styles.
