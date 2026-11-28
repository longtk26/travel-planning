# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project status

Travel planning web app for Vietnam destinations (MVP = Đà Lạt): a time-blocked itinerary, transport and stay suggestions, and a shared group fund backed by a real bank account via SePay.

Built so far: the Epic 1 backend, traveller side only (admin parts are deferred to Epic 8; see the "Deferred" section of the epic). There is no frontend yet.

## Commands (run in `backend/`)

```bash
cp .env.example .env && make db && make up   # Postgres via docker compose + migrations (golang-migrate CLI)
make seed && make import                     # seed destinations + import Đà Lạt places CSV
make run                                     # API on :8080
make test                                    # go test ./...
go test ./app/modules/discovery/domain/rules -run TestFewReviews   # single test
make sync | make worker every=6h | make recompute destination=da-lat   # Google sync / ranking jobs
```

The CLI (`go run ./cmd/cli <command>`) builds the same Fx container as the API via `app.BuildCLIContainer` but never starts HTTP. Without `GOOGLE_PLACES_API_KEY`, Google calls are skipped and places carry curated data only.

## Repository layout

- `pdm/README.md` — product vision, epic index, research summary, **open questions**. Read it first.
- `pdm/epic{N}_{name}/epic{N}_{name}.md` — one file per epic, containing user stories with acceptance criteria.
  - Story IDs: `E{epic}-S{n}` (e.g. `E6-S3`). Stories reference each other by ID across epics.
  - Priority: **P0** = MVP must-have, **P1** = MVP nice-to-have, **P2** = later.
  - Suggested build order: **8 (auth only) → 1 → 2 → 5 → 6 → 7 → 3 → 4**, then the rest of 8.
- `backend/` — Go + Gin API, bootstrapped from the template (module `github.com/longtk26/travel-planning/backend`). `backend/README.md` lists endpoints and env vars.
  - `app/modules/discovery/` — Epic 1. Destinations and places live in **one** module because each needs the other (overview needs top places, place import needs destination bounds); two Fx modules would form a dependency cycle. `ports/in.IDiscoveryJobs` is what the CLI (and later the admin CMS) calls; `ports/out.IGooglePlacesProvider` is the Google adapter.
  - `domain/rules/` holds the pure, unit-tested logic: ranking, opening hours → minute-of-week intervals, validation.
  - Use-case tests run against in-memory fakes (`internal/use-cases/fakes_test.go`); repository SQL has no automated tests, so verify it against a real Postgres when you change queries.
  - `auth`/`users` are template leftovers (sign-in is a stub). Epic 8 replaces them.
- `.agents/skills/gin-skills/` — backend conventions (Go + Gin). Read `SKILL.md` before any backend work.
- `.agents/skills/nextjs-skills/` — frontend conventions (Next.js). Read `SKILL.md` before any frontend work.

## Planned stack (from Epic 8, still to be confirmed in a tech design)

Gin REST API + PostgreSQL, Next.js (SSR for SEO pages), a background worker for sync/webhook processing, and Redis for cache/queues.

- **Backend** (already bootstrapped in `backend/` from the `feat/go-gin` template branch; migrations run with `make up`, not `make mgup` as the skill says).
  Architecture: per-module clean layers (`domain/`, `infrastructure/<adapter>/`, `ports/in|out/`, `internal/use-cases/` with one use case per file, no service layer), wired with Uber Fx, GORM, zerolog, and raw SQL migrations in `migrations/`.
- **Frontend**: created with `pnpx create-next-app@latest`. Use `pnpm`/`pnpx` only, never npm or yarn. shadcn/ui primitives are added via `pnpx shadcn@latest add <name>`. React Query handles server state, Zustand handles client state, and React Hook Form + Zod handles forms. Auth tokens live in cookies via Server Actions, never in `localStorage`.

## Product constraints that shape the architecture

These come from `pdm/README.md` §3. Keep them in mind when designing anything:

- **The app must never hold funds** (Decree 52/2024/ND-CP licensing). The group fund is the treasurer's own bank account, linked through their own SePay account (OAuth2). The app only *reads* transactions via webhook and keeps the ledger. Contributions are matched by a VietQR memo code (e.g. `TP8K2 MEM03`). Expenses must also support manual entry, because money-out events are not reported by every bank.
- **Google Places ToS**: `place_id` may be stored indefinitely and is the key to Google. Other Google content (rating, location, hours) is cached for **at most 30 days**. Google content must not be shown on non-Google maps (map provider is an open question). In code this means: Google data lives only in `place_google_snapshots`, it is read only while `expires_at > now`, a DB check constraint enforces the 30-day limit, every Google call must first succeed `reserveGoogleCall(ctx, sku)` (atomic, per-SKU monthly cap kept under Google's 1,000 free calls, plus a daily budget, both in Pacific Time like Google billing) so the app never pays, and photos are proxied so the API key never reaches the browser. Never add a Google call that skips the reservation.
- **Place ranking** uses a Bayesian weighted rating, not raw stars, combined with interest fit, seasonality/open-now and an editorial boost. Curated admin data plus refreshed Google data is a hybrid approach.
- **Itinerary generation** works as: retrieve candidates → LLM proposes → a deterministic validator enforces hard constraints (opening hours, travel time, meals, check-in/out) → repair loop → fall back to curated templates. Never trust LLM output alone for hard constraints.
- **Localisation**: `vi` is the default and `en` is secondary; content fields use `_vi`/`_en` with fallback to `vi`. Format VND as `1.250.000 ₫`, dates as `dd/MM/yyyy`, timezone Asia/Ho_Chi_Minh. Search is diacritic-insensitive.

## Git conventions

- Use Conventional Commits: `type(scope): summary`, with types such as `feat`, `fix`, `docs`, `chore`, `refactor`, `test`. Scope is optional (e.g. `docs(pdm): ...`).
- **No AI attribution watermarks.** Do not add `Co-Authored-By: Claude ...` trailers, "Generated with Claude Code" lines, or similar to commit messages or PR descriptions.
- `origin` is `https://github.com/longtk26/travel-planning.git`. Check `git remote -v` before pushing.
