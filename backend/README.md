# Travel Planning — Backend

Go + Gin REST API (Uber Fx, GORM, PostgreSQL). Bootstrapped from the `feat/go-gin` template; conventions in
[`../.agents/skills/gin-skills`](../.agents/skills/gin-skills/SKILL.md).

## Getting started

```bash
cp .env.example .env
make db                 # Postgres via docker compose (set DB_PORT in .env if 5432 is taken)
make up                 # apply migrations (needs the golang-migrate CLI, see below)
make seed               # the 16 destinations from seeds/destinations.json (no Google calls)
go run ./cmd/cli discover-places   # find places on Google for every destination (~7 calls each, skips fresh ones)
make run                # API on :8080
```

Or from the repo root: `make be` does all of the above.

Install the migration CLI once: `go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest`.

**Where places come from.** Destinations are a short curated list (name, province, center, `radius_km`). Places are
discovered from Google: one Text Search per category inside the destination's area, Google's place type decides the
category, hotels/spas/services are skipped, and each place gets a default tag and visit duration. Discovery runs from
the CLI/worker only (never on a visitor request) and refreshes a destination after 25 days. A curated CSV
(`make import`, e.g. `seeds/places/da-lat.csv`) is an optional editorial layer that discovery never overwrites.
Without `GOOGLE_PLACES_API_KEY`, discovery is skipped.

## Commands

| Command | What it does |
|---|---|
| `make test` | All unit tests (`go test ./...`); single test: `go test ./app/modules/discovery/domain/rules -run TestFewReviews` |
| `make sync` | Refresh Google snapshots once (E1-S4) |
| `make worker every=6h` | Run the sync on an interval (long-running) |
| `make recompute destination=da-lat` | Recompute ranking scores (all destinations when omitted) |
| `make usage` | This month's Google calls per SKU vs. caps |
| `make newmg name=add_x` | New SQL migration pair |

The CLI behind these is `go run ./cmd/cli <command>`; it shares the API's Fx container without starting HTTP.

## Discovery API (Epic 1, public)

All endpoints accept `lang=vi|en` (Vietnamese default, English falls back to Vietnamese).

| Endpoint | Notes |
|---|---|
| `GET /api/v1/destinations?q=` | Published + coming-soon cards; `q` is diacritic-insensitive (`da lat`, `Đà Lạt`, `dalat`) |
| `GET /api/v1/destinations/:slug` | Overview (vi or en slug), weather, areas, budget, top 10 eligible places, SEO slugs |
| `GET /api/v1/destinations/:slug/places` | `category`, `tags=a,b` (all), `area`, `price_max`, `open_now`, `sort=score\|distance\|price`, `lat`/`lng`, `page`, `page_size≤50` |
| `GET /api/v1/places/:id` | Detail with opening hours, photos, editorial note, Google Maps deep link |
| `GET /api/v1/places/:id/photos/:index?max_width=` | 302 to a short-lived Google photo URL (keeps the API key server-side; billable) |

Google-sourced fields come with `attribution: {provider: "Google Maps", required: true}` — the UI must display it.

## Google Places rules baked into the code

- Only `google_place_id` is stored permanently. Other Google content lives in `place_google_snapshots` with
  `expires_at ≤ fetched_at + 30 days` (DB check constraint) and is never read once expired.
- The sync refreshes snapshots expiring within `GOOGLE_SNAPSHOT_REFRESH_BEFORE_DAYS`, deletes those it could not refresh
  in time, auto-hides `CLOSED_PERMANENTLY` places and flags them `needs_review`. Flagged places are skipped by later
  syncs until an admin clears the flag (Epic 8).
- **Free-tier guard.** Each SKU we use (Text Search Enterprise, Place Details Enterprise, Place Details Photos) gets
  1,000 free calls per month. Before every Google call the app atomically reserves it in `google_api_usage`
  (Postgres advisory lock, so concurrent requests cannot overshoot) and refuses once
  `GOOGLE_PLACES_MONTHLY_CAP_*` (default 950, per SKU) or `GOOGLE_PLACES_DAILY_CALL_BUDGET` is reached. Days and
  months follow Google's billing timezone (Pacific Time). When refused: the sync stops and logs `ALERT`, the import
  falls back to curated data for rows needing that SKU, and the photo endpoint returns 503.
  Check usage with `make usage`. Calls made outside the app (Cloud Console tests, other projects using the same
  billing account) are not counted, which is what the 50-call margin is for.
- Ranking: Bayesian weighted rating per destination + category (`domain/rules/ranking.go`), adjusted by
  `editorial_boost`. Places under `RANKING_MIN_REVIEW_COUNT` reviews are not eligible for recommendations unless boosted;
  browse lists eligible places first.

## Seed data

`seeds/destinations.json` (weather, budget) and `seeds/places/da-lat.csv` (durations, notes) are **approximate
placeholder content** — review before launch. Ticket prices are left blank on purpose rather than guessed.
