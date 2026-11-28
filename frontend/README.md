# Travel Planning — Frontend

Next.js 16 (App Router, Cache Components) + Tailwind v4 + shadcn/ui + TanStack Query.
Conventions: [`../.agents/skills/nextjs-skills`](../.agents/skills/nextjs-skills/SKILL.md). Use `pnpm`/`pnpx` only.

## Run

```bash
cp .env.example .env   # API_BASE_URL, NEXT_PUBLIC_SITE_URL, NEXT_PUBLIC_GOOGLE_MAPS_EMBED_API_KEY
pnpm install
pnpm dev               # http://localhost:3000 (the Go API must run on API_BASE_URL)
```

Or from the repo root: `make be` and `make fe`.

## Pages (Epic 1)

| Vietnamese (default) | English | |
|---|---|---|
| `/` | `/en` | Destinations with diacritic-insensitive search |
| `/da-lat` | `/en/dalat` | Destination overview (SSR, hreflang/canonical) |
| `/da-lat/dia-diem` | `/en/dalat/places` | Browse places: category, tags, open now, price, sort, show more |
| `/da-lat/dia-diem/:id` | `/en/dalat/places/:id` | Place detail, photos, opening hours, map embed |

## Notes

- The map embed key is shipped to the browser. Use a dedicated key restricted to **Maps Embed API** and your
  site's **HTTP referrers**; never reuse the backend Places key.
- Destination hero images come from `hero_image_url` in `backend/seeds/destinations.json` (empty for now, so a
  typographic panel is shown).
