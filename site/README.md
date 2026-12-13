# Trivialize promo site

Static marketing site: two HTML pages in `public/`, styled with Tailwind CSS v4 compiled by the Tailwind CLI. No JavaScript.

- `npm install` once, then `make site` from the repo root (watcher + server on http://localhost:3003).
- `npm run build` writes minified CSS to `public/styles.css`, which is gitignored, so the host must run the build and serve `public/`.
- Design tokens live in `@theme` in `src/input.css`. The accent colour is `--color-accent`; `public/favicon.svg` repeats it and must be changed alongside.
- Images in `public/assets/` are pre-generated 800/1400/2200w WebP and AVIF; there is no image pipeline.
