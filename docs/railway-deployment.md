# Railway deployment

Deploying Trivialize to Railway at `app.trivialize.me`, leaving the apex `trivialize.me` free for a future promo site.

## Current state

- Railway project `trivialize` exists (workspace "Matt Burgess's Projects", environment `production`) and is linked to this repo. It has no resources yet.
- Infrastructure is defined in `.railway/railway.ts` (Railway IaC; SDK installed via the root `package.json`). `railway config plan` reports 4 to add, 1 to change, 0 to destroy:
  - `postgres`: Railway Postgres 18
  - `backend`: `/backend` via its Dockerfile, migrations run pre-deploy (`/app/migrate`), `uploads` volume at `/data`, healthcheck `/api/health`
  - `frontend`: `/frontend` via Railpack, `npm start`, reaches the backend over private networking, healthcheck `/login`
- All code is pushed to `main`, so services build as soon as they are created.

## Checklist

- [x] Get approval for the plan, then run `railway config plan` again and `railway config apply`
- [x] Choose the production admin email (`ADMIN_USER`)
- [x] Set the `preserve()`d secrets on `backend` without echoing them: `JWT_SECRET` (generated), `TRIVIALIZE_COMPANY_ID` (new UUID), `ADMIN_USER`, `ADMIN_PASS` (generated; readable in the Railway dashboard)
- [x] Confirm both services reach `SUCCESS` and the pre-deploy migration ran
- [x] Seed once: `railway ssh --service backend` and run `SEED_DATA=true /app/seed`
- [x] Add `app.trivialize.me` to `frontend` with the CLI or dashboard (IaC can't register custom domains), then add the DNS records at the registrar
- [x] Record the domain in `.railway/railway.ts` (`railway config pull --force` would overwrite the hand-written file, so read it with `--json` and add it by hand), then check that `railway config plan` shows no changes
- [x] Log in, browse questions, upload a document and confirm it survives a redeploy

## Things to know

- `railway.json` / `railway.toml` stopped being read on 2026-12-01. Use `.railway/railway.ts` only.
- Never run `railway config apply --yes` or `--confirm-destructive` without explicit approval of that exact plan.
- The seeder creates three accounts: admin (`ADMIN_USER`, no content), your own (`DEV_USER`, with sample content) and the shared demo. It skips accounts that already exist, so running it twice is safe, but it always resets the demo.
- The `demo-reset` cron service deletes the demo company (its content cascades) and reseeds it nightly at 03:00 Bangkok time. Anyone can enter the demo at `/demo`; uploads are refused for it.
- Uploads are served through the frontend's `/uploads/*` passthrough, so the backend needs no public domain.
- `BODY_SIZE_LIMIT=16M` on the frontend lets uploads up to the backend's 15MB limit through the form actions.
- Google OAuth isn't wired into the SvelteKit frontend yet. When it is, add `GOOGLE_*` to the backend and register `https://app.trivialize.me/auth/callback/google` with Google.

## Demo and dev account (TRIV-1)

- [x] Set `DEV_USER` and `DEV_PASS` on `backend`
- [x] Merge, then run `railway config plan` and confirm it only adds `demo-reset` and the two variables before `railway config apply`
- [x] Confirm the pre-deploy migration reached version 3 (cascading deletes)
- [x] Seed again: `railway ssh --service backend` and run `SEED_DATA=true /app/seed`
- [x] Open `https://app.trivialize.me/demo` and check the banner, then log in as `DEV_USER`
- [x] Run the `demo-reset` service once by hand and confirm it succeeds

## Promo site (TRIV-12)

The `site` service builds `/site` with Railpack (`npm run build`) and serves `site/public` as a static Website from Railway's CDN. The Website switch, the output directory (`public`) and the fallback file (deliberately empty) are dashboard settings that IaC can't express; only the `cdn.enabled` the switch turns on is recorded in `.railway/railway.ts`.

Don't set `RAILPACK_SPA_OUTPUT_DIR`: it marks the site as a single-page app, which makes Railway detect `index.html` as the fallback file and serve the landing page with a 200 for every unknown path.

- [x] Merge the TRIV-12 PR, then run `railway config plan` and confirm it only adds `site` before `railway config apply`
- [x] Confirm the `site` deployment reaches `SUCCESS`
- [x] Add `trivialize.me` to `site` with the CLI and record it in `.railway/railway.ts` (`railway config plan` shows no changes)
- [x] At Namecheap, add the `_railway-verify` TXT record and an ALIAS record for `@` pointing at the target from `railway domain status trivialize.me --service site`, then wait for the certificate
- [x] Switch `site` to a Website in the dashboard and record `cdn: { enabled: true }` in `.railway/railway.ts` (`railway config plan` shows no changes)
- [x] Check that an unknown path returns a 404 rather than the landing page (fixed by setting the output directory explicitly and deleting `RAILPACK_SPA_OUTPUT_DIR`)
- [ ] Decide whether `www.trivialize.me` should exist; Railway can't redirect it to the apex on its own
- [x] Make the `og:image` URLs absolute on both pages now that the domain is known

## Follow-ups

- [ ] Upgrade local Docker Postgres from 17 to 18 to match production (needs a dump/restore; the data volume can't be upgraded in place)
- [ ] Decide on TypeScript 7 (SvelteKit 3 targets TypeScript 6)
