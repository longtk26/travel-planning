# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project status

Travel planning web app for Vietnam destinations (MVP = Đà Lạt): a time-blocked itinerary, transport and stay suggestions, and a shared group fund backed by a real bank account via SePay.

The repo is **pre-code**. It holds product definition docs (`pdm/`) and agent skill guides (`.agents/skills/`). There is no application code, build, lint or test setup yet. Do not invent commands; add them here once the backend and frontend exist.

## Repository layout

- `pdm/README.md` — product vision, epic index, research summary, **open questions**. Read it first.
- `pdm/epic{N}_{name}/epic{N}_{name}.md` — one file per epic, containing user stories with acceptance criteria.
  - Story IDs: `E{epic}-S{n}` (e.g. `E6-S3`). Stories reference each other by ID across epics.
  - Priority: **P0** = MVP must-have, **P1** = MVP nice-to-have, **P2** = later.
  - Suggested build order: **8 (auth only) → 1 → 2 → 5 → 6 → 7 → 3 → 4**, then the rest of 8.
- `.agents/skills/gin-skills/` — backend conventions (Go + Gin). Read `SKILL.md` before any backend work.
- `.agents/skills/nextjs-skills/` — frontend conventions (Next.js). Read `SKILL.md` before any frontend work.

## Planned stack (from Epic 8, still to be confirmed in a tech design)

Gin REST API + PostgreSQL, Next.js (SSR for SEO pages), a background worker for sync/webhook processing, and Redis for cache/queues.

- **Backend** is bootstrapped from the template branch, not written from scratch:
  `git clone -b feat/go-gin --single-branch https://github.com/longtk26/template-frameworks.git <name>`, then `rm -rf .git`, `cp .env.example .env`, `go mod tidy`, `make mgup` (apply SQL migrations), `make run`.
  Architecture: per-module clean layers (`domain/`, `infrastructure/<adapter>/`, `ports/in|out/`, `internal/use-cases/` with one use case per file, no service layer), wired with Uber Fx, GORM, zerolog, and raw SQL migrations in `migrations/`.
- **Frontend**: created with `pnpx create-next-app@latest`. Use `pnpm`/`pnpx` only, never npm or yarn. shadcn/ui primitives are added via `pnpx shadcn@latest add <name>`. React Query handles server state, Zustand handles client state, and React Hook Form + Zod handles forms. Auth tokens live in cookies via Server Actions, never in `localStorage`.

## Product constraints that shape the architecture

These come from `pdm/README.md` §3. Keep them in mind when designing anything:

- **The app must never hold funds** (Decree 52/2024/ND-CP licensing). The group fund is the treasurer's own bank account, linked through their own SePay account (OAuth2). The app only *reads* transactions via webhook and keeps the ledger. Contributions are matched by a VietQR memo code (e.g. `TP8K2 MEM03`). Expenses must also support manual entry, because money-out events are not reported by every bank.
- **Google Places ToS**: `place_id` may be stored indefinitely and is the key to Google. Other Google content (rating, location, hours) is cached for **at most 30 days**. Google content must not be shown on non-Google maps (map provider is an open question).
- **Place ranking** uses a Bayesian weighted rating, not raw stars, combined with interest fit, seasonality/open-now and an editorial boost. Curated admin data plus refreshed Google data is a hybrid approach.
- **Itinerary generation** works as: retrieve candidates → LLM proposes → a deterministic validator enforces hard constraints (opening hours, travel time, meals, check-in/out) → repair loop → fall back to curated templates. Never trust LLM output alone for hard constraints.
- **Localisation**: `vi` is the default and `en` is secondary; content fields use `_vi`/`_en` with fallback to `vi`. Format VND as `1.250.000 ₫`, dates as `dd/MM/yyyy`, timezone Asia/Ho_Chi_Minh. Search is diacritic-insensitive.

## Git conventions

- Use Conventional Commits: `type(scope): summary`, with types such as `feat`, `fix`, `docs`, `chore`, `refactor`, `test`. Scope is optional (e.g. `docs(pdm): ...`).
- **No AI attribution watermarks.** Do not add `Co-Authored-By: Claude ...` trailers, "Generated with Claude Code" lines, or similar to commit messages or PR descriptions.
- `origin` is `https://github.com/longtk26/travel-planning.git`. Check `git remote -v` before pushing.
