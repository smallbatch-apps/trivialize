# Trivialize promo site — build brief

Build the marketing site for **Trivialize**, a tool for people who run trivia nights (quizmasters, pub-quiz hosts, event organisers). The site is promotional only: it sells the product. It is **not** the Trivialize app itself, so don't build any app functionality.

The design is finished and approved. Build it as **plain static HTML styled with Tailwind CSS**, matching the design closely.

## What's in this folder

```
design/
  index.html      ← landing page, the source of truth for layout and copy
  pricing.html    ← pricing page
  assets/         ← the four product images used on the landing page
design-source/    ← the original design-tool files (reference only, don't build from these)
```

Open `design/index.html` and `design/pricing.html` in a browser to see the target. Every style is inline, so the markup shows exact sizes, colours and spacing. Translate those values into Tailwind classes. Where a value isn't on Tailwind's default scale, use an arbitrary value (e.g. `max-w-[38rem]`, `shadow-[0_30px_70px_rgba(21,23,28,0.12)]`) rather than rounding it to the nearest utility.

## Stack and constraints

- Two static HTML files, Tailwind CSS v4 built with the Tailwind CLI (`@tailwindcss/cli`), and nothing else.
- **No JavaScript framework and no bundler.** No JavaScript at all unless something truly needs it; nothing in this design does.
- **No Tailwind CDN script in production.** Compile the CSS to a file and link it.
- Load fonts from Google Fonts with a `<link>` in each page's `<head>`: **Space Grotesk** (500, 700) for headings and **Inter** (400–700) for body text.

Suggested layout:

```
src/input.css        ← @import "tailwindcss"; + @theme tokens + a few @layer components
public/index.html
public/pricing/index.html   (or public/pricing.html — see Routes)
public/assets/…      ← optimised images
public/styles.css    ← compiled output
package.json         ← "dev" (CLI --watch) and "build" (CLI --minify) scripts
```

The Tailwind CLI scans the HTML files for class names, so make sure the `@source` or content detection covers `public/**/*.html`.

## Design tokens

Define these in `@theme` in `src/input.css`, so they become utilities like `bg-bg`, `text-ink`, `text-muted`, `bg-accent`, `font-display`:

```css
@theme {
  --color-bg: #F5F6F8;
  --color-surface: #FFFFFF;
  --color-ink: #15171C;
  --color-muted: #4A4F5C;
  --color-border: #E1E4EC;
  --color-chip: #E4E7F0;
  --color-chip-ink: #2E3340;
  --color-accent: #2B45E0;
  --color-badge-green: #E3F4EC;
  --color-badge-green-ink: #0B5D3B;
  --color-quote-sub: #B9BECB;
  --font-display: "Space Grotesk", system-ui, sans-serif;
  --font-sans: "Inter", system-ui, sans-serif;
}
```

**The accent colour must stay a single token** (`--color-accent`). The owner may switch it later to the app's own rust red, so that has to be a one-line change. Never hard-code `#2B45E0` in the HTML.

Radii: buttons 10–12px, cards 20px, image frames 18px (with a 10px inner radius), pricing card 28px, hero image 20px. Shadows are in the design HTML; copy them as arbitrary values.

To avoid repeating long class strings, you may define a small number of component classes in `@layer components` with `@apply`, e.g. `.btn-primary`, `.card`, `.badge`, `.screenshot-frame`. Keep it to the few things that repeat many times. Everything else stays as utilities in the markup.

## Routes

| URL | Design file |
|---|---|
| `/` | `design/index.html` |
| `/pricing` | `design/pricing.html` |

Use `public/pricing/index.html` so `/pricing` works on any static host without rewrites, or `pricing.html` if the host is configured for clean URLs. Say which you chose.

In-page anchors on `/`: `#top`, `#how`, `#features`, `#start`. Links from the pricing page to "How it works" and "Features" go to `/#how` and `/#features`.

The header and footer appear on both pages. With only two pages, duplicating that markup is fine; don't add a templating system just for this.

## Landing page (`/`), from top to bottom

1. **Header:** logo (a "T" in an accent square, plus the "Trivialize" wordmark) and nav links: How it works, Features, Pricing, Sign in, plus a **Get started** button. Wraps on narrow screens (`flex-wrap`). On the pricing page, mark Pricing as the current page (`aria-current="page"`, underlined).
2. **Hero:** the pill "For quizmasters and trivia-night hosts", the H1 "Run the quiz. Skip the spreadsheet." (`clamp(48px, 6.6vw, 88px)`; use an arbitrary `text-[clamp(...)]`), one paragraph of intro text, the Get started button and a "See how it works" link, then `hero-slide` at full width at its natural shape (2190×1128) with a 20px radius and a large soft shadow. No frame or padding around the image.
3. **Feature grid** (`#how`): the H2 "Manage your questions and answers all in one place." at the full container width, then **six cards** in a grid using `grid-cols-[repeat(auto-fit,minmax(min(320px,100%),1fr))]`, which gives three across on desktop:
   - Add your questions
   - Build the round
   - Manage events and venues
   - Create and export slide decks: badge **Almost done** (green)
   - Event management: badge **Coming soon** (grey)
   - Lose the pen and paper: badge **Coming soon** (grey)
4. **Feature rows** × 3 (`#features`): two columns, text and screenshot, with the sides alternating. Each collapses to one column below roughly 1000px (`lg:` breakpoint), with the **text above the image** when stacked. In the design HTML, the middle row has the image first in the markup, so use `order-*` to fix it on mobile.
   - "See all your questions. Add, edit and improve." with `question-bank` (text left)
   - "Ten sport questions for round three? One click." with `round-builder` (image left on desktop)
   - "Your round, ready for the big screen." with an **Almost done** badge and `slide-deck` (text left)

   Screenshots sit in a white frame with 10px padding and an 18px radius, at each image's natural shape. Don't crop them.
5. **Testimonial:** full-width dark band (`bg-ink`): the quote "This is a gamechanger" and the attribution "Cav".
6. **Final call to action** (`#start`): centred H2 "Your next quiz night, sorted in minutes.", one line of text and a Get started button.
7. **Footer:** wordmark on the left; links on the right: Pricing, Privacy, Terms, Contact.

Content sits in a `max-w-[1200px] mx-auto px-8` container throughout. Use the copy **exactly as written in `design/index.html`**, including curly apostrophes and the em dashes.

## Pricing page (`/pricing`)

Header and footer as on the landing page. The centred H1 is "One price. Everything included." with one line under it. Then one plan card (`max-w-[760px]`, 2px accent border, 28px radius) in two columns that stack on mobile:
- **Left:** "Trivialize", **$29.95** per month, one line of text and a Get started button.
- **Right:** a list of five items, each with the accent check icon (inline SVG with `stroke="currentColor"` and `text-accent`, so it follows the token).

It's a single fixed price with no tiers.

## Links that aren't known yet

The destinations for **Get started**, **Sign in**, **Privacy**, **Terms** and **Contact** aren't decided. Use `href="#"` and mark each one with a `<!-- TODO: link -->` comment beside it. In your summary, list every placeholder with its file and line, so the owner can fill them in. Every Get started button on both pages should end up pointing at the same URL.

## Responsive and accessibility requirements

- The design is fluid. Check it at 390px wide: no sideways scrolling, nav wraps, the card grid drops to one column, feature rows stack with the text first.
- Use semantic HTML: `header`/`nav`/`main`/`section`/`footer`, a single `h1` per page, real `<a>` elements for every button-styled link, `aria-label="Main"` and `aria-label="Footer"` on the two navs, and `aria-hidden="true"` on decorative SVGs and the logo mark.
- Every screenshot needs meaningful alt text. Copy it from the design HTML.
- Keep text contrast at least as high as in the design. Don't lighten `muted`.
- Add a visible focus style for links and buttons (e.g. `focus-visible:outline-2 outline-offset-2 outline-accent`).

## Images

The four assets are large (2,200–2,900px wide). For each, create around 800w, 1400w and 2200w versions in WebP, plus AVIF if convenient, and serve them with `<picture>` / `srcset` / `sizes`. Set `width`/`height` attributes so the layout doesn't shift while they load. Lazy-load everything below the hero (`loading="lazy"`); load the hero eagerly with `fetchpriority="high"`. Commit the generated files; don't add an image pipeline to the build.

## Page metadata

- `<meta name="viewport">`, a `<title>` and a meta description for each page.
- Open Graph and Twitter card tags, using the hero slide as the share image.
- A favicon based on the "T" logo mark (an SVG favicon is fine).

## Done when

- [ ] `/` and `/pricing` match the design files side by side at 1440px and 390px.
- [ ] The copy is identical to the design.
- [ ] There's no JavaScript framework, no bundler and no Tailwind CDN script; `npm run build` produces minified CSS.
- [ ] The accent colour is a single `@theme` token, used everywhere.
- [ ] All placeholder links are marked with TODO comments and listed in your summary.
- [ ] Lighthouse accessibility score is 95 or higher, and there are no console errors.
