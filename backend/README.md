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

## Deploy (Docker)

Two images, built from `backend/Dockerfile` and `frontend/Dockerfile`; `docker-compose.deploy.yml` at the repo root wires
them for a single server (Postgres + API + worker + web) and documents the steps.

**API image** (`docker build -t travel-planning-api backend`): the API and the CLI, migrations and seeds. Its
entrypoint takes a command:

| Command | What it does |
|---|---|
| `api` (default) | Applies pending migrations (`MIGRATE_ON_START=true`), then serves on `$PORT` (8080). `GET /healthz` for probes |
| `migrate` | Applies migrations and exits |
| `setup` | Migrate, seed destinations/templates/transport/areas and discover places, rentals and stays on Google (skipped without a key). The production counterpart of `make be`'s setup: run it once per release as a one-off job |
| `worker` | `sync-places` every `WORKER_EVERY` (6h): Google snapshot refresh + discovery for stale destinations |
| `cli …` | Any CLI command, e.g. `cli google-usage` |

Production settings on top of `.env.example`:

- `ENV=production` (Secure cookies: serve the site over **HTTPS**), `APP_BASE_URL=https://<your domain>`.
- Google sign-in: add `https://<your domain>/api/v1/auth/google/callback` as an authorised redirect URI.
- Database: either `DB_URL` (e.g. `postgresql://user:pass@host/db?sslmode=require`; used by the app and the
  migrations, special characters in the password URL-encoded) or `DB_HOST/PORT/USER/PASSWORD/NAME` with
  `DB_SSLMODE=require` for managed Postgres. On Neon, use the direct host (no `-pooler`): migrations take a session lock.
- `GOOGLE_PLACES_API_KEY` (Places API (New) + Geocoding API enabled) — the monthly caps keep usage in the free tier.
- Destinations on request are prepared by the API process (`DESTINATION_REQUESTS_PREPARE=true`); with several API
  replicas each claims work safely.

**Web image** (`frontend/Dockerfile`, Next.js standalone server on :3000): build args `API_BASE_URL` (how the web
container reaches the API, e.g. `http://api:8080`), `NEXT_PUBLIC_SITE_URL` and `NEXT_PUBLIC_GOOGLE_MAPS_EMBED_API_KEY`.
The `/api/v1` rewrite is fixed at build time while server components read `API_BASE_URL` at runtime, so give the
container the same value. Only the web container needs to be public: browsers reach the API through `/api/v1` on the
site's own domain. Its health probe is `/favicon.ico`.

### Fly.io (API) + Vercel (web)

`backend/fly.toml` describes the API app (region `sin`); launch it from GitHub with `backend` as the working directory.
The web app runs on Vercel.

1. **Postgres**: any managed Postgres (Neon, Supabase, Fly Managed Postgres…). Set the API's secrets:
   `fly secrets set DB_URL='postgresql://…?sslmode=require' --app travel-planning` (Neon: the direct host, no
   `-pooler`), and `GOOGLE_PLACES_API_KEY`, `GOOGLE_OAUTH_CLIENT_ID`, `GOOGLE_OAUTH_CLIENT_SECRET`, `ADMIN_EMAILS`.
2. **API** (`travel-planning`): each deploy runs `migrate` as the release command, then starts two processes from
   the same image, `app` (HTTP API, always on: it prepares requested destinations in the background) and `worker`.
3. **Seed once**: `fly ssh console --app travel-planning -C "docker-entrypoint setup"`.
4. **Web on Vercel**: root directory `frontend`, environment variables `API_BASE_URL=https://travel-planning.fly.dev`
   (used at build by the `/api/v1` rewrite and at runtime), `NEXT_PUBLIC_SITE_URL=https://<vercel domain>` and
   `NEXT_PUBLIC_GOOGLE_MAPS_EMBED_API_KEY` (optional, homepage map). Redeploy after changing them.
5. **`APP_BASE_URL`** in `backend/fly.toml` = the Vercel domain (Secure cookies, sign-in callback); redeploy the API.
6. **Google sign-in**: add `https://<vercel domain>/api/v1/auth/google/callback` as an authorised redirect URI.

App names are global on Fly: if you rename the API app, update `API_BASE_URL` on Vercel.

## Commands

| Command | What it does |
|---|---|
| `make test` | All unit tests (`go test ./...`); single test: `go test ./app/modules/discovery/domain/rules -run TestFewReviews` |
| `make sync` | Refresh Google snapshots once (E1-S4) |
| `make worker every=6h` | Run the sync on an interval (long-running); each pass also deletes expired bank details (Epic 7) |
| `make recompute destination=da-lat` | Recompute ranking scores (all destinations when omitted) |
| `make usage` | This month's Google calls per SKU vs. caps |
| `make newmg name=add_x` | New SQL migration pair |
| `make transport` | Upsert curated transport from `seeds/transport.json` (validates the whole file first) |
| `make areas` | Upsert curated stay areas from `seeds/accommodation.json` (validates the whole file first) |
| `make stays destination=da-lat force=1` | Find places to stay on Google (6 Text Search calls per destination, refreshed every 25 days; the worker also runs it) |
| `make providers destination=da-lat force=1` | Find rental providers on Google (3 Text Search calls per destination, refreshed every 25 days; the worker also runs it) |

The CLI behind these is `go run ./cmd/cli <command>`; it shares the API's Fx container without starting HTTP.
`go run ./cmd/cli purge-payouts` deletes members' bank details past their expiry on its own.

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

### Destinations on request

The homepage search ("Bạn muốn đi đâu?") finds any place, in Vietnam or abroad (E1-S12). Known destinations match by
name; anything else is looked up with the **Geocoding API** (one reserved call, `geocoding.request` SKU, 10,000 free/month, its own daily
budget; results cached ≤ 30 days in `geocode_cache`). A place inside one of our destinations (a landmark of Hà Nội)
leads to that destination.

| Endpoint | Notes |
|---|---|
| `GET /api/v1/destination-lookup?q=&lang=` | `{destinations, area, map_search, too_broad}`: known destinations, or a Google `area` (place id, name, province, country, center, radius, viewport) not in the notebook |
| `POST /api/v1/destination-requests` | Signed in. `{place_id}` of a looked-up area → creates a destination (`origin = requested`, places only) and queues it; 202 `{slug, prep_state}`. 429 `REQUEST_CAP` (monthly cap, default 50) / `REQUEST_LIMIT` (5 per traveller per day) |
| `GET /api/v1/my-destinations?lang=` | Signed in. "Điểm đến của bạn" (E1-S13): the 8 last opened requested destinations this traveller asked for or opened, as cards plus `prep_state` |
| `PUT /api/v1/my-destinations/:slug` | Signed in. Puts a destination at the top of the list (the pages of a requested destination call it; curated ones are ignored). Asking for a destination does this too |
| `DELETE /api/v1/my-destinations/:slug` | Signed in. Takes it off this traveller's list only |

The list (`user_destinations`) is personal data: private to its owner, deleted with the account. It never touches
`last_viewed_at`, so showing it cannot trigger a refresh; searches are never stored.

The **preparer** runs inside the API process (`StartPreparer`, never in a request; `DESTINATION_REQUESTS_PREPARE=false`
turns it off, `go run ./cmd/cli prepare-destinations` drains the queue by hand). Each pass refreshes Google coordinates
due within 5 days (they are Google content, ≤ 30 days, refreshed by place id), then claims one destination
(`SKIP LOCKED`) and runs the usual place discovery (7 Text Search calls): `queued → running → ready`, or `failed`
(`quota`, `no_places`). Outside Vietnam the queries are in English and `regionCode` follows the destination's country.
Requested destinations are left out of the homepage list and of the scheduled jobs (discovery,
stays, rental shops, transport seeds); their places are re-discovered when someone views them and they are older than
the refresh window. The overview adds `origin`, `prep_state`, `prep_error` and `place_id`; trips carry
`destination.requested` (no stay or transport tabs). Planning uses the rule-based planner (no curated template).

**Outside Vietnam.** Destinations have a `country_code` (ISO 3166-1 alpha-2, `''` when Google gives none) and a time
zone used for "open now": `time_zone` is our own lookup (`pkg/timezone`, IANA `zone.tab`), overridden by
`google_time_zone` until it expires (≤ 30 days, DB check; the preparer purges it). Cards, the overview and the lookup's
`area` carry `country_code`; trips carry `destination.abroad` and `destination.country_code`. When `abroad`, `cost` and
`estimate_per_person` are null, items only show amounts the traveller entered, legs have no fares, and the transport
endpoints answer 404.

## Transport API (Epic 3)

| Endpoint | Notes |
|---|---|
| `GET /api/v1/destinations/:slug/transport?origin=hcm\|hanoi&lang=` | Public guide: intercity options from the origin (departures with arrival times, price per person one way, operators with phone/Zalo/booking links, "needs review" when not verified within 90 days), arrival points and transfers, local prices per mode, ride-hailing apps and taxis, rental directory |
| `GET /api/v1/trips/:id/transport?lang=` | Trip page (edit-token cookie): the guide for the trip's origin, every local mode estimated with the itinerary's distances (recommended one flagged), current choice |
| `PUT /api/v1/trips/:id/transport` | Replace the choice: `outbound`/`return` `{route_id, depart_time}`, `arrival_transfer`, `local_mode`. Sets arrive/depart times and the transfer/boarding blocks, re-times day 1 and the last day as a new itinerary version |

The trip page (`GET /api/v1/trips/:id`) then carries the transport on arrival/departure items, legs priced with the
chosen local mode (rented vehicles are paid per day, not per ride), and intercity, rental and transfer costs.
Changing the departure city or hand-setting an arrival/departure time drops the routes it invalidates.

Rental shops are discovered on Google (Text Search with a contact field mask, same Enterprise SKU and reservation as
places). Their name, phone and rating live in `transport_provider_snapshots` (≤ 30 days, DB check); a shop without
an unexpired snapshot is not listed. Shops without a phone, hotels, dealers and garages are skipped.

## Accommodation API (Epic 4)

| Endpoint | Notes |
|---|---|
| `GET /api/v1/destinations/:slug/stays?budget=&party=&type=&area=&lang=` | Public: curated areas with typical double-room prices, stays ranked (Bayesian rating + boost, fit to budget/group), top 3 flagged, priced per night and per room split |
| `GET /api/v1/stays/:id/book?channel=agoda\|booking\|traveloka&checkin=&checkout=&adults=&rooms=&trip=` | Records the click (`accommodation_clicks`) and 302s to the partner's search with name, dates and guests; `AGODA_AFFILIATE_CID` / `BOOKING_AFFILIATE_AID` are appended when set |
| `GET /api/v1/trips/:id/stay?type=&area=&lang=` | Trip page (cookie): areas ranked by km/day to the itinerary's first/last stops, stays ranked for the trip, the current choice |
| `PUT /api/v1/trips/:id/stay` | `accommodation_id` (null clears), `room_option`, `booked`, `actual_total_vnd`. Days with a check-in/out are pushed later where the ride to/from the stay no longer fits; `overfull_days` lists days that now break hard constraints (regenerate them) |

Places to stay are discovered on Google (one Text Search per type: hotel, homestay, villa, resort, hostel, glamping),
classified by a type word in the name, then Google's primary type, then the query. Google gives no room prices, so
prices are **estimates** from the area's curated typical price for the trip's budget (or Google's price level when
present), scaled per unit type; the UI labels them. Lists show no photos (each photo is a billable call); cards link
to the place on Google Maps. The chosen stay's location is used for check-in/out legs and validation **in memory
only**: it is stripped before the itinerary is saved and never sent to the browser.

## Accounts (Google sign-in only)

| Endpoint | Notes |
|---|---|
| `GET /api/v1/auth/google?next=/path` | Starts Google sign-in (authorization code + PKCE, state and nonce in a 10-minute httpOnly cookie) |
| `GET /api/v1/auth/google/callback` | Google returns here: the ID token's issuer, audience, expiry and nonce are checked, the account is created or refreshed, a session cookie is set, and the browser goes back to `next` (`?auth=failed` on error) |
| `GET /api/v1/auth/me` | `{user, google_enabled}`; `user` is null when signed out |
| `POST /api/v1/auth/logout` | Revokes the session |

Set `GOOGLE_OAUTH_CLIENT_ID` / `GOOGLE_OAUTH_CLIENT_SECRET` (a *Web application* OAuth client) and `APP_BASE_URL`; the
client's authorised redirect URI must be `<APP_BASE_URL>/api/v1/auth/google/callback` (the browser reaches the API
through the Next.js rewrite). Sessions live in the `tp_session` httpOnly cookie (Lax, Secure outside development):
only the token's SHA-256 is stored; it rotates after `SESSION_ROTATE_HOURS` (the old token works 2 more minutes for
parallel requests) and expires after `SESSION_MAX_AGE_DAYS` without use. Signing in while holding an anonymous trip's
edit-token cookie attaches the trip to the account; from then on only the account (and its group's members) can open
it.

## Group trips (Epic 5)

| Endpoint | Who | Notes |
|---|---|---|
| `POST /api/v1/trips/:id/group` | owner, signed in | Creates the group (owner = member M01) and a 14-day invite link |
| `GET /api/v1/trips/:id/group` | members | Members, roles, codes, activity; the invite and members' emails for the owner only |
| `PATCH /api/v1/trips/:id/group` | owner | `name`, `edit_permission` (`owner` \| `members`) |
| `POST /api/v1/trips/:id/group/invite` | owner | `{action: regenerate \| revoke}` |
| `POST /api/v1/trips/:id/group/members` | owner | `{email}`: an email with an account joins at once (Google name and photo); otherwise the member waits with a placeholder and is linked the first time that email signs in with Google. 409 when already in the group |
| `PATCH /api/v1/trips/:id/group/members/:memberId` | owner | `{role: treasurer \| member}` (treasurer needs an account; one at a time) |
| `POST /api/v1/trips/:id/group/members/:memberId/owner` | owner | Hands the trip over |
| `DELETE /api/v1/trips/:id/group/members/:memberId?confirm=true` | owner, or self to leave | 409 without `confirm` when the member has cost notes; their lines stay |
| `POST` / `DELETE /api/v1/trips/:id/group/members/:memberId/claim` | owner | Approve / reject a user's claim of a guest slot |
| `GET /api/v1/invites/:code` | anyone | Invite preview (trip, owner, member count, guest names to claim) |
| `POST /api/v1/invites/:code/join` | signed in | Join, or `{claim_member_id}` to claim a guest slot (pending until approved) |
| `GET /api/v1/trips/:id/costs` | members | Cost notes, every member's bill, transfers, the itinerary's places, the E2-S8 estimate |
| `POST` / `PUT` / `DELETE /api/v1/trips/:id/costs[/:noteId]` | members (edit: author, owner, treasurer) | `split_mode: equal` (participants, default all) or `exact` (shares must add up) |

Every trip endpoint also returns `access` on the trip page (`role`, `can_edit`, `can_manage`, `is_group`): members see
the plan and may edit it only when the owner chose "all members". Cost notes keep only the place id (its Google name
is read live). Amounts are whole VND; an equal split's remainder goes 1 ₫ at a time to the first members by code.

## Settle up (Epic 7)

The app never holds or moves money and never connects to a bank (Epic 6 / SePay was cut). Members share where they
want to be paid back for this trip only, transfer with their own banking apps, and record it here.

| Endpoint | Who | Notes |
|---|---|---|
| `PUT /api/v1/trips/:id/payouts/:memberId` | that member, or owner/treasurer for a member without an account | `{qr}`: the text the browser read from a bank QR (422 when it is not a VietQR), or `{bank_bin, account_number, account_name}` typed by hand. Only bank + account are kept |
| `PUT /api/v1/trips/:id/payouts/:memberId/image` | same | Raw image body (PNG/JPEG/WebP, ≤ 1 MB, type sniffed): a QR that is not a bank QR, shown as is |
| `DELETE /api/v1/trips/:id/payouts/:memberId` | same | |
| `GET /api/v1/trips/:id/payouts/:memberId/image` | members | `Cache-Control: private, no-store` |
| `POST /api/v1/trips/:id/payments` | payer, receiver, owner/treasurer | `{from_member_id, to_member_id, amount_vnd, note}`; confirmed at once when the receiver records it |
| `POST /api/v1/trips/:id/payments/:paymentId/confirm` | receiver (owner/treasurer for a member without an account) | |
| `DELETE /api/v1/trips/:id/payments/:paymentId` | receiver, owner/treasurer; payer until confirmed | |
| `GET /api/v1/banks` | anyone | NAPAS banks (BIN, name) for typing an account by hand |

The costs view (`GET /trips/:id/costs`) adds `settle` (transfers left, each with a VietQR payload for exactly that
amount and the memo `DIDAU <code> <name>`), `payments`, `payouts` (members only) and `settled`. Sent payments count in
balances at once so a transfer is not suggested twice. Bank details expire 30 days after the trip (at least a week
after they were added) and are deleted as soon as the group is settled.

## Admin monitoring (E8-S9)

Read-only reports for the Google accounts in `ADMIN_EMAILS` (comma-separated, read at startup; empty = nobody). Every
route is under `/api/v1/admin`, whose group requires an admin (401 signed out, 403 otherwise; `no-store`). `GET
/api/v1/auth/me` adds `user.is_admin`, only to show the menu.

| Endpoint | Notes |
|---|---|
| `GET /admin/overview` | Alerts (critical first, rules in `admin/domain/rules/alerts.go`), headline numbers, Google limits |
| `GET /admin/google?days=7\|30\|90` | Limits per SKU and per day with refusals and reset times, calls per billing day, purposes, who caused calls, failures by code |
| `GET /admin/users?q=&sort=last_seen\|created\|trips\|google&days=&page=&page_size=` | Stats, new and active users per day (Vietnam time), the list. Who opened it is logged |
| `GET /admin/activity?days=` | Trips, plans with LLM tokens and cost, top destinations, requested destinations, booking clicks |
| `GET /admin/system?days=` | Requests and errors per day and route, data freshness, database size |

The admin module's `ReportRepository` reads every module's tables: it is a read model, it never writes, and no other
module may use it. Tracking: `users.last_seen_at` (at most every 5 minutes) and `user_active_days` (400 days),
`google_api_calls` (90 days), `google_api_usage.refused`, `api_request_stats` (per hour, method, route pattern and
status; 90 days; counted in memory, saved every 15 s and on shutdown). No search text, IP address or real path is stored.

**Over a limit** the API answers 429 with `code` `GOOGLE_DAILY_LIMIT` or `GOOGLE_MONTHLY_LIMIT` and
`details.reset_at`, or `GOOGLE_LIMIT` (no time) when Google itself refuses: for the lookup, for photos, and for asking
for (or retrying) a destination, which needs room for its 7 calls. Background jobs stop instead, as before.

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
  falls back to curated data for rows needing that SKU, and travellers get a 429 (see Admin monitoring).
  `googleCall` (`internal/use-cases/google-calls.go`) is the only way to call Google: it reserves the first attempt and
  every retry, and logs the call. Errors are `GoogleError` codes without the URL (Geocoding's contains the key).
  Check usage with `make usage` or on `/admin`. Calls made outside the app (Cloud Console tests, other projects using the same
  billing account) are not counted, which is what the 50-call margin is for.
- Ranking: Bayesian weighted rating per destination + category (`domain/rules/ranking.go`), adjusted by
  `editorial_boost`. Places under `RANKING_MIN_REVIEW_COUNT` reviews are not eligible for recommendations unless boosted;
  browse lists eligible places first.

## Seed data

`seeds/destinations.json` (weather, budget) and `seeds/places/da-lat.csv` (durations, notes) are **approximate
placeholder content** — review before launch. Ticket prices are left blank on purpose rather than guessed.

Destination photos (`hero_image_url`) are self-hosted copies of free-licence photos from **Wikimedia Commons** in
`frontend/public/images/destinations/<slug>.jpg` (1200 px wide, JPEG q76, metadata stripped). Each one needs
`hero_image_credit` (`author`, `license`, `license_url`, `source_url`) in the seed — the import refuses a photo without
it — and the photo-credits page (`/nguon-anh`, `/en/photo-credits`, linked from the footer) lists author, licence and
source for every photo; the photos themselves carry no text. Never use Google Places
photos here: they are billable per view and may not be stored.

`seeds/transport.json` (routes, departures, prices, arrival transfers, operator hotlines) is also **approximate
placeholder content**: every option ships with `verified_at: null`, so the UI shows it as indicative until an admin
verifies it (Epic 8). Local per-day/per-km prices default to national averages in
`app/modules/transport/domain/rules/local.go` unless a destination overrides them in the seed.

`seeds/accommodation.json` (areas, typical room prices per budget) is **approximate placeholder content** as well;
unit price factors and capacities (family room, dorm bed, whole villa) are in
`app/modules/accommodation/domain/rules/price.go`.
