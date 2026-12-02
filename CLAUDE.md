# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project status

Travel planning web app for Vietnam destinations (MVP = 16 popular destinations, plus any place on request, abroad too): a time-blocked itinerary, transport and stay suggestions, and for groups a shared cost book with a bill per member and settling up via bank QRs. The app never holds money; the SePay group fund (Epic 6) was cut on 2026-11-28.

Built so far, traveller side only (backend and frontend): Epic 1 (Destination Discovery), Epic 2 (Itinerary Planning), Epic 3 (Transportation, S1–S5), Epic 4 (Accommodation, S1–S4), Epic 5 (Group Trip: groups, invites, members added by email, roles, cost notes per place, member bills) with **Google sign-in as the only account type**, Epic 7 S5/S6/S10 (Settle up: transfers with a filled-in VietQR, payments and confirmations, bank details per trip only), and read-only admin monitoring (E8-S9: users, Google usage and limits, activity, system). Other admin parts are deferred to Epic 8; see each epic's "Deferred" / "Not built yet" sections.

## Commands

Day to day, from the repo root (needs `backend/.env` and `frontend/.env`, copied from their `.env.example`):

```bash
make be        # create DB in the Postgres container (PG_CONTAINER, default "postgres") if missing, migrate, seed the
               # 16 destinations, discover places on Google for stale destinations, seed templates and transport,
               # seed stay areas, discover rental providers and places to stay, then run the API on :8080
make fe        # pnpm install if needed, then Next.js dev server on :3000 (uses the API on :8080)
make test      # backend go test + frontend tsc and eslint
make discover  # destination=da-nang force=1 to redo one | make import: optional curated CSV | make usage: Google calls vs. caps
make transport # re-seed backend/seeds/transport.json | make providers: rental shops from Google (destination=, force=1)
make stays     # seed stay areas + find places to stay on Google (destination=, force=1)
```

Backend only (in `backend/`):

```bash
go test ./app/modules/discovery/domain/rules -run TestFewReviews   # single test
make sync | make worker every=6h | make recompute destination=da-lat   # Google sync / ranking jobs
make newmg name=add_x                                              # new SQL migration pair
```

Deploy: `backend/Dockerfile` (API + CLI + migrations + seeds; entrypoint commands `api`, `migrate`, `setup`, `worker`, `cli …`), `frontend/Dockerfile` (Next.js standalone; `API_BASE_URL` is a build arg and a runtime env), and `docker-compose.deploy.yml` for a single server, or the API on Fly.io (`backend/fly.toml`) with the web app on Vercel; see `backend/README.md` "Deploy".

The CLI (`go run ./cmd/cli <command>`) builds the same Fx container as the API via `app.BuildCLIContainer` but never starts HTTP. Without `GOOGLE_PLACES_API_KEY`, Google calls are skipped and places carry curated data only.

## Repository layout

- `pdm/README.md` — product vision, epic index, research summary, **open questions**. Read it first.
- `pdm/epic{N}_{name}/epic{N}_{name}.md` — one file per epic, containing user stories with acceptance criteria.
  - Story IDs: `E{epic}-S{n}` (e.g. `E6-S3`). Stories reference each other by ID across epics.
  - Priority: **P0** = MVP must-have, **P1** = MVP nice-to-have, **P2** = later.
  - Suggested build order: **8 (auth only) → 1 → 2 → 5 → 7 → 3 → 4**, then the rest of 8 (Epic 6 was cut).
- `backend/` — Go + Gin API, bootstrapped from the template (module `github.com/longtk26/travel-planning/backend`). `backend/README.md` lists endpoints and env vars.
  - `app/modules/discovery/` — Epic 1. Destinations and places live in **one** module because each needs the other (overview needs top places, place import needs destination bounds); two Fx modules would form a dependency cycle. `ports/in.IDiscoveryJobs` is what the CLI (and later the admin CMS) calls; `ports/out.IGooglePlacesProvider` is the Google adapter.
  - Places are **discovered from Google** (`internal/use-cases/discover-places.go`, categories/type mapping in `domain/rules/discovery.go`), never seeded by hand: destinations are a short list in `seeds/destinations.json`. A fully automatic destination list was tested and rejected (Google has no "popular cities" ranking; see Epic 1 key decisions). Discovery runs from the CLI/worker only, never per request — except **destinations on request** (homepage search: Geocoding lookup, then a background preparer in the API process, `internal/use-cases/destination-requests.go` + `preparer.go`; requested destinations have `origin = requested`, places only, and are left out of the homepage list and scheduled jobs). They may be **abroad** (E1-S12): `country_code` + time zone on the destination; outside Vietnam nothing priced in VND, no ride apps and no transport may be shown (`PlanningDestination.Abroad`), and opening hours use `rules.Location(destination, now)`, never `vntime`. Embedded maps always keep `region=VN` (disputed borders). Travellers find theirs again in "Điểm đến của bạn" on the homepage (E1-S13, `user_destinations`: private, removable, never a view or a Google call; searches are never stored). Curated CSV places (`source = curated`) are never overwritten by discovery.
  - `domain/rules/` holds the pure, unit-tested logic: ranking, top-places diversification, discovery classification, opening hours → minute-of-week intervals, validation.
  - Use-case tests run against in-memory fakes (`internal/use-cases/fakes_test.go`); repository SQL has no automated tests, so verify it against a real Postgres when you change queries.
  - `app/modules/itinerary/` — Epic 2: trips (anonymous, edit-token cookie), generation, editing, versions, cost. Also owns the trip's transport choice (`GET/PUT /trips/:id/transport`).
  - `app/modules/transport/` — Epic 3: curated routes/arrival transfers/local prices (`seeds/transport.json`, all "needs review" until verified) and rental providers discovered on Google via discovery's `ports/in.IBusinessSearch` (Google content in `transport_provider_snapshots`, ≤ 30 days). Offers `ports/in.ITransportCatalog` to the itinerary module; dependency direction is discovery → transport → itinerary, never back.
  - `app/modules/accommodation/` — Epic 4: curated areas (`seeds/accommodation.json`) and places to stay discovered on Google (snapshots ≤ 30 days; prices are area-based estimates). Offers `ports/in.IStayCatalog` to the itinerary module (discovery → accommodation → itinerary). The chosen stay's Google location is applied to check-in/out items in memory only and stripped before saving or serialising.
  - `app/modules/account/` — Google sign-in only (OIDC + PKCE), sessions in the httpOnly `tp_session` cookie (hashed, rotated). `middlewares.Session` puts the signed-in user on every request; `middlewares.CurrentUser(c)` reads it, `middlewares.RequireUser()` guards routes.
  - `app/modules/admin/` — E8-S9: read-only monitoring for `ADMIN_EMAILS` (`middlewares.RequireAdmin` on the whole `/api/v1/admin` group), UI at `/admin` (`src/features/admin`). Its repository reads every module's tables and nothing may depend on it. Monitoring never stores search text, IPs, real paths, trip content or what a traveller opened.
  - Group trips (Epic 5) live **inside** `app/modules/itinerary/` (a group is 1:1 with a trip and trip access depends on membership; a separate module would form an Fx cycle). Trip use cases take a `Caller` (edit token + user) and `tripAccess` decides view/edit/manage: anonymous trips open with their token, owned trips only for the owner and joined members. Settle up (Epic 7) is in the same module: `internal/use-cases/settle.go` (payouts, payments) on top of `rules.BuildBill`.
- `frontend/` — Next.js 16 (App Router, **Cache Components on**), Tailwind v4, shadcn/ui (radix-nova), TanStack Query. Next 16 differs from older versions: read `frontend/AGENTS.md` and the bundled docs in `frontend/node_modules/next/dist/docs/` before changing routing, caching or data fetching.
  - i18n: every route lives under `app/[lang]` (vi, en). `src/proxy.ts` serves Vietnamese **without** a prefix (`/da-lat/dia-diem/...` is rewritten to `/vi/da-lat/places/...`; also `len-ke-hoach`, `chuyen-di`, `di-chuyen`, `cho-o`, `nhom`, `chi-phi`, `tham-gia`, `nguon-anh`) and English under `/en`. Build links with `src/i18n/routes.ts`, never by hand. Strings live in `src/i18n/dictionaries/{vi,en}.json`; client components receive the slice they need as props.
  - Data: server components fetch the Go API inside `<Suspense>` and call `connection()` first so `next build` never needs the API. The browser uses same-origin `/api/v1/*` (rewritten to the API in `next.config.ts`), so there is no CORS and photo URLs work. With Cache Components, a mid-stream `notFound()`/redirect keeps HTTP 200 (Next adds `noindex` / a client redirect); this is expected.
  - Google photos: each one shown is a billable call, so only the first photo loads with the detail page and lists show none. Destination hero photos are self-hosted Wikimedia Commons photos (`public/images/destinations/`) that must carry `hero_image_credit` in `seeds/destinations.json`; credits are listed on `/nguon-anh` (footer link), never printed on the photo. `NEXT_PUBLIC_GOOGLE_MAPS_EMBED_API_KEY` is public by design: it must be a separate key restricted to the Maps Embed API and HTTP referrers.
  - Design tokens are in `src/app/globals.css` (slate neutrals, single terracotta accent, dark mode via `prefers-color-scheme`). Use tokens, never raw colors; cards `rounded-2xl`, controls pills. If a CSS change does not show up after `pnpm build`, delete `frontend/.next` (Turbopack cache).
- `.agents/skills/gin-skills/` — backend conventions (Go + Gin). Read `SKILL.md` before any backend work.
- `.agents/skills/nextjs-skills/` — frontend conventions (Next.js). Read `SKILL.md` before any frontend work.
- `.agents/skills/impeccable/` — design guidance, used in **markdown-only mode**: never run `scripts/impeccable` (it downloads and executes a prebuilt binary; the user declined that). Follow its "Launcher unavailable" path.

## Planned stack (from Epic 8, still to be confirmed in a tech design)

Gin REST API + PostgreSQL, Next.js (SSR for SEO pages), a background worker for sync jobs (`make worker`), and Redis for cache/queues if needed (with SePay gone there are no webhooks to queue).

- **Backend** (already bootstrapped in `backend/` from the `feat/go-gin` template branch; migrations run with `make up`, not `make mgup` as the skill says).
  Architecture: per-module clean layers (`domain/`, `infrastructure/<adapter>/`, `ports/in|out/`, `internal/use-cases/` with one use case per file, no service layer), wired with Uber Fx, GORM, zerolog, and raw SQL migrations in `migrations/`.
- **Frontend**: created with `pnpx create-next-app@latest`. Use `pnpm`/`pnpx` only, never npm or yarn. shadcn/ui primitives are added via `pnpx shadcn@latest add <name>`. React Query handles server state, Zustand handles client state, and React Hook Form + Zod handles forms. Auth tokens live in cookies via Server Actions, never in `localStorage`.

## Product constraints that shape the architecture

These come from `pdm/README.md` §3. Keep them in mind when designing anything:

- **The app must never hold or move funds** (Decree 52/2024/ND-CP licensing) and never connects to a bank. Members pay each other with their own banking apps; the app records payments and receivers confirm them. A member's bank QR is read **in the browser** and only the bank (BIN) + account are stored; we draw a VietQR per transfer with the amount and memo (`itinerary/domain/rules/vietqr.go`). Bank details are personal data (Decree 13/2023): members only, deleted when the group is settled or 30 days after the trip.
- **Google Places ToS**: `place_id` may be stored indefinitely and is the key to Google. Other Google content (rating, location, hours) is cached for **at most 30 days**. Google content must not be shown on non-Google maps (map provider is an open question). In code this means: Google data lives only in `place_google_snapshots`, it is read only while `expires_at > now`, a DB check constraint enforces the 30-day limit, every Google call goes through `uc.googleCall(ctx, sku, …)`, which must first reserve it and each retry (atomic, per-SKU monthly cap kept under Google's 1,000 free calls, plus a daily budget, both in Pacific Time like Google billing) so the app never pays, and photos are proxied so the API key never reaches the browser. Never add a Google call that skips `googleCall`. Over a limit travellers get a 429 (`GOOGLE_DAILY_LIMIT` / `GOOGLE_MONTHLY_LIMIT` with `details.reset_at`, `GOOGLE_LIMIT`), never a silent empty answer; the frontend shows it with `lib/google-limit.ts`.
- **Place ranking** uses a Bayesian weighted rating, not raw stars, combined with interest fit, seasonality/open-now and an editorial boost. Curated admin data plus refreshed Google data is a hybrid approach.
- **Itinerary generation** works as: retrieve candidates → LLM proposes → a deterministic validator enforces hard constraints (opening hours, travel time, meals, check-in/out) → repair loop → fall back to curated templates. Never trust LLM output alone for hard constraints.
- **Localisation**: `vi` is the default and `en` is secondary; content fields use `_vi`/`_en` with fallback to `vi`. Format VND as `1.250.000 ₫`, dates as `dd/MM/yyyy`, timezone Asia/Ho_Chi_Minh. Search is diacritic-insensitive.

## Git conventions

- Use Conventional Commits: `type(scope): summary`, with types such as `feat`, `fix`, `docs`, `chore`, `refactor`, `test`. Scope is optional (e.g. `docs(pdm): ...`).
- **No AI attribution watermarks.** Do not add `Co-Authored-By: Claude ...` trailers, "Generated with Claude Code" lines, or similar to commit messages or PR descriptions.
- `origin` is `https://github.com/longtk26/travel-planning.git`. Check `git remote -v` before pushing.
