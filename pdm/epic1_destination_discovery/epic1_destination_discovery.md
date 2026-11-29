# Epic 1 — Destination Discovery

> Status: IN PROGRESS · Priority: P0 · 16 destinations, places discovered from Google · Traveller side first; admin curation deferred until Epic 8 (see [Deferred](#deferred-until-epic-8-admin))

## Goal

Let a user pick one of Vietnam's popular destinations (MVP: **16 destinations**, from Hà Nội to Phú Quốc) and browse the
best places there (attractions, food, cafés, viewpoints, markets, nightlife, nature), ranked by trustworthy signals
(Google Maps rating + review count, optional editorial curation), so the itinerary engine (Epic 2) has good candidates.

## Scope

- **In:** destination catalog, place (POI) catalog per destination, Google Places sync, ranking, filters, place detail page.
- **Out:** user-generated reviews (later), destinations outside Vietnam.

## Key decisions / constraints

- **Places come from Google, not from seeded files.** Destinations are a short curated list (name, province, center,
  search radius); places are *discovered* automatically with Google Text Search per category inside each destination's
  area. Curated CSVs remain an optional editorial layer.
- Why not discover the destinations too: a test (2026-11-28, 5 Text Search calls) showed Google has no "popular cities"
  ranking. "Top attractions in Vietnam" returned 60 of 84 results in Hồ Chí Minh City, missed Đà Lạt, Hạ Long, Sa Pa and
  Nha Trang, and post-2025 addresses group Hội An under Đà Nẵng and Phú Quốc under An Giang.
- Discovery runs in the backend job (setup/worker), never on a visitor request: pages read only our DB (fast), and the
  number of Google calls is fixed (~7 per destination per 25 days, ~112/month for 16 destinations).
- `place_id` from Google is stored permanently; Google content (rating, userRatingCount, hours, lat/lng, photos, and the
  name/address of discovered places) is cached **≤ 30 days** then refreshed (Google ToS). Curated fields are stored permanently.
- Every Google call is reserved against a per-SKU monthly cap kept under Google's free tier (1,000/month per SKU).
- Ranking uses a **Bayesian weighted rating**, not raw stars (see [README §3.1](../README.md#31-choosing-places--can-we-use-google-maps-ratings)).
- Google Places calls always use a minimal **field mask** to control cost.

## Data model (draft)

- `destination`: id, slug (`da-lat`), slug_en (`dalat`), name/tagline/intro (`_vi`, `_en`), province, center lat/lng,
  radius_km + search bounds (derived from center and radius), hero image, best months, optional curated extras (typical
  weather by month, top areas, budget per person per day), status (draft / coming_soon / published), search_key
  (diacritic-free), places_discovered_at.
- `place`: id, destination_id, source (`curated` from CSV / `google` from discovery), google_place_id, name, category (attraction / food / cafe / viewpoint / market / nightlife / nature),
  tags (`sunrise`, `check-in`, `family`, `rainy-day-ok`…), suggested_duration_min, best_time_of_day, ticket_price_vnd,
  avg_spend_vnd, editorial_note (`_vi`, `_en`), editorial_boost (−2…+2), hidden (bool), needs_review (bool + reason), area/cluster,
  score + breakdown (R, v, C, m, weighted_rating, eligible, computed_at).
- `place_google_snapshot`: place_id, rating, user_rating_count, price_level, business_status, opening_hours (json), lat, lng,
  photo refs, fetched_at (expires_at = fetched_at + 30d).
- `place_opening_period`: place_id, open/close minute-of-week (Asia/Ho_Chi_Minh) derived from the snapshot → fast "open now" filter;
  deleted with the snapshot.
- `google_api_usage`: date, SKU, calls → cost metrics and daily budget cap.

---

## Stories

### E1-S1 — Browse and choose a destination (P0)

**As a** traveller **I want** to see a list of supported Vietnamese destinations **so that** I can pick where to go.

**Acceptance criteria**
- Home page shows Vietnam's popular destinations: 3 featured, then all destinations (name, province, short tagline,
  best season, number of places).
- Search by name with and without diacritics (`da lat`, `Đà Lạt`, `dalat` all match).
- Selecting a destination opens its overview page and starts the trip setup flow (Epic 2).
- Draft destinations are never returned by the public API (admin preview is deferred to Epic 8).
- MVP ships with 16 destinations: Hà Nội, Hạ Long, Đà Nẵng, Hội An, Đà Lạt, Phú Quốc, TP. Hồ Chí Minh, Sa Pa, Ninh Bình,
  Huế, Nha Trang, Quy Nhơn, Mũi Né, Phong Nha, Cần Thơ, Vũng Tàu. A destination whose places are not discovered yet
  says so instead of showing an empty page.

### E1-S2 — Destination overview page (P0)

**As a** traveller **I want** an overview of the destination **so that** I know what to expect before planning.

**Acceptance criteria**
- Shows: name, province, number of places, best time to visit, top 10 places (E1-S5 ranking, at most 3 per category so
  one highly rated category cannot fill the list).
- Curated extras are shown only when present (MVP: Đà Lạt): intro, typical weather by month, top areas, budget per day.
- Shows a call-to-action "Plan my trip" → Epic 2.
- Page is SEO-friendly (SSR, meta tags, `vi` and `en` slugs).

### E1-S3 — Discover places from Google; optional curated import (P0)

**As the** system **I want** to fill every destination with places from Google Maps **so that** travellers see real,
current places without anyone seeding them by hand.

**Acceptance criteria**
- A CLI command seeds the destination list from a JSON file (upsert by slug; bounds derived from center + radius_km).
- Discovery runs one Google Text Search per category ("điểm tham quan", "danh lam thắng cảnh", "điểm ngắm cảnh",
  "quán ăn đặc sản", "quán cà phê", "chợ", "phố đêm/bar") restricted to the destination's bounds, up to 10 results each.
- Google's place type decides the category (e.g. `coffee_shop` → café, `beach` → nature); hotels, spas and services are
  skipped; duplicates across searches are saved once. Discovered places get a default tag and visit duration per category.
- Discovered places store `google_place_id` + snapshot; their Google name/address are refreshed on every run.
  Curated places are never overwritten (only their snapshot is refreshed).
- A destination is re-discovered after 25 days (configurable, < 30); fresh ones are skipped unless forced.
  A run stopped by the Google quota does not mark the destination as discovered, so the next run retries it.
- Optional curated layer: a CLI command bulk imports places from a CSV (name, google_place_id or query, category, tags, duration,
  best time of day, ticket price, avg spend, area, note, editorial boost).
- Rows with only a `query` are resolved with Google Text Search restricted to the destination's bounds → stores
  `google_place_id` + initial snapshot. Rows with a `google_place_id` fetch an initial snapshot via Place Details.
  Without a Google API key, places are imported with curated data only.
- Each place must have a valid category and at least one tag; invalid rows are reported and skipped.
- Import is idempotent (upsert by `google_place_id`, else by destination + name) and recomputes scores afterwards.

### E1-S4 — Google Places sync job (P0)

**As the** system **I want** to refresh Google data for places on a schedule **so that** ratings and hours are current and we stay within Google ToS.

**Acceptance criteria**
- The worker first re-runs discovery for stale destinations (refreshes all their places with ~7 Text Search calls),
  then refreshes any remaining snapshot due before `expires_at` (≤ 30 days) using Place Details with a fixed field mask (`rating,userRatingCount,regularOpeningHours,location,priceLevel,photos,businessStatus`).
- Snapshots past 30 days that fail to refresh are **deleted** (not displayed stale); place falls back to curated data only.
- Places with `businessStatus = CLOSED_PERMANENTLY` are auto-hidden and flagged (`needs_review`) for admin review.
- Job is idempotent, rate-limited, retries with backoff, and records API cost metrics (calls per SKU).
- Daily API budget cap is configurable; job stops and alerts when reached.

### E1-S5 — Place ranking score (P0)

**As a** traveller **I want** places ranked by real quality **so that** I don't get trapped by places with few or fake reviews.

**Acceptance criteria**
- `weighted_rating = (v/(v+m))·R + (m/(v+m))·C` computed per place, where `C` = mean rating and `m` = configurable percentile (default p70) of review counts **within the same destination + category**.
- Places with `userRatingCount` below a configurable minimum (default 30) are excluded from auto-recommendations unless `editorial_boost > 0`.
- Final score = weighted_rating, adjusted by `editorial_boost`; stored and recomputed after each sync.
- Unit tests cover: few-reviews 5.0★ ranks below many-reviews 4.6★; boost/hidden overrides.
- Score breakdown per place (R, v, C, m, boost) is stored so the admin page (deferred) can show it.

### E1-S6 — Browse and filter places (P0)

**As a** traveller **I want** to browse places in a destination by category and tag **so that** I can find what fits me.

**Acceptance criteria**
- List + map view; filter by category, tags, price, "open now", area; sort by score (default), distance, price.
- Each card shows: name, category, rating & review count (with Google attribution), suggested duration, ticket price, area.
- Pagination / infinite scroll; response < 500 ms p95 from our DB (no live Google call on list).
- Map display complies with the map-provider decision (see README open question 1).

### E1-S7 — Place detail page (P0)

**As a** traveller **I want** details for a place **so that** I can decide whether to include it.

**Acceptance criteria**
- Shows: photos, rating, review count, opening hours, ticket/avg spend, suggested duration, best time of day, editorial note, "Open in Google Maps" deep link (uses `place_id`).
- "Add to my trip" button (if a trip is in progress, Epic 2).
- Google content shown with required attribution.

### E1-S8 — Interest-based personalisation (P1)

**As a** traveller **I want** recommendations that match my interests **so that** I see what I care about first.

**Acceptance criteria**
- User selects interests (nature, food, cafés, photography/check-in, nightlife, culture, adventure, family-friendly).
- Ranking multiplies score by an interest-fit factor based on place tags (configurable weights).
- Without interests, default ranking (E1-S5) is used.

### E1-S9 — Seasonality and weather awareness (P2)

**As a** traveller **I want** to know if places suit my travel dates **so that** I avoid closed or poor-weather spots.

**Acceptance criteria**
- Places can be tagged with seasonal windows (e.g. flower seasons: dã quỳ Nov, mai anh đào Jan–Feb).
- Weather forecast for trip dates shown on destination page when dates are within forecast range; outdoor places get a warning if heavy rain is forecast and `rainy-day-ok` alternatives are suggested.

### E1-S10 — Suspicious review detection (P2)

**As an** admin **I want** flags on places whose ratings look manipulated **so that** I can review them.

**Acceptance criteria**
- Flag when review count grows > X% within one sync period with rating ≥ 4.8, or rating ≥ 4.9 with count < threshold.
- Flagged places appear in an admin queue; admin can hide or clear the flag.

---

## Destination photos (2026-11-29)

- Hero photos come from **Wikimedia Commons** (free licences: CC BY, CC BY-SA, CC0), picked by hand per destination,
  self-hosted in the frontend (`public/images/destinations/`) and credited on a photo-credits page linked from the
  footer (`/nguon-anh`: author → file page, licence → licence deed). Google Places photos are not used for destinations: each view
  is billable and they may not be stored. Without a photo, the drawn poster is shown.

## Deferred until Epic 8 (admin)

Moved out of the P0 traveller-first pass because they need authenticated admin/editor roles:

- **Admin place curation** (was in E1-S3): search Google Places from the back-office and import a result; edit curated
  fields, set `editorial_boost`, mark `hidden`, merge duplicates; audit log of who changed what.
- **Score breakdown page** (was in E1-S5): admin view of R, v, C, m, boost per place (data is already stored).
- **Review queue** (from E1-S4): list places with `needs_review` (e.g. closed permanently) and clear the flag.
- **Admin preview** of draft destinations (from E1-S1).
