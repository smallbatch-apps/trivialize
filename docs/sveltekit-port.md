# SvelteKit Port

Potential replacement of the Next.js frontend with SvelteKit (~50/50 likelihood).

## Motivation

The current Next.js app uses a naive client-only pattern to avoid SSR/hydration complexity.
SvelteKit's simpler data loading model may be a better fit for this architecture.

## Checklist

- [ ] Evaluate SvelteKit's auth story (currently using Next.js with Google OAuth)
- [ ] Spike a SvelteKit version of a representative page
- [ ] Assess React Hook Form + React Query equivalents (superforms, sveltekit-query, etc.)
- [x] Decision: proceed or stay on Next.js
- [ ] Port pages
- [ ] Port components
- [x] Remove `next/` directory
