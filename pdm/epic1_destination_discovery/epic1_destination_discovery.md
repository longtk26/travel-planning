# Epic 1 — Destination Discovery

> Status: IN PROGRESS · Priority: P0 · Traveller side first; admin curation deferred until Epic 8 (see [Deferred](#deferred-until-epic-8-admin))

## Goal

Let a user pick a Vietnamese destination (MVP: **Đà Lạt**) and browse the best places there — attractions, food, cafés,
viewpoints — ranked by trustworthy signals (Google Maps rating + review count + editorial curation), so the itinerary
engine (Epic 2) has high-quality candidates.

## Scope

- **In:** destination catalog, place (POI) catalog per destination, Google Places sync, ranking, filters, place detail page.
- **Out:** user-generated reviews (later), destinations outside Vietnam.

## Key decisions / constraints

- `place_id` from Google is stored permanently; Google content (rating, userRatingCount, hours, lat/lng, photos) is cached
  **≤ 30 days** then refreshed (Google ToS). Our own curated fields are stored permanently.
- Ranking uses a **Bayesian weighted rating**, not raw stars (see [README §3.1](../README.md#31-choosing-places--can-we-use-google-maps-ratings)).
- Google Places calls always use a minimal **field mask** to control cost.

## Data model (draft)

- `destination`: id, slug (`da-lat`), slug_en (`dalat`), name/tagline/intro (`_vi`, `_en`), province, center lat/lng,
  search bounds (rectangle for Google Text Search), hero image, best months, typical weather by month, top areas,
  budget per person per day (min/max VND), status (draft / coming_soon / published), search_key (diacritic-free).
- `place`: id, destination_id, google_place_id, name, category (attraction / food / cafe / viewpoint / market / nightlife / nature),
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
- Home page shows published destinations as cards (image, name, short tagline, best season).
- Search by name with and without diacritics (`da lat`, `Đà Lạt`, `dalat` all match).
- Selecting a destination opens its overview page and starts the trip setup flow (Epic 2).
- Draft destinations are never returned by the public API (admin preview is deferred to Epic 8).
- MVP ships with Đà Lạt only; others show "coming soon" if listed.

### E1-S2 — Destination overview page (P0)

**As a** traveller **I want** an overview of the destination **so that** I know what to expect before planning.

**Acceptance criteria**
- Shows: intro, best time to visit, typical weather by month, top areas, top 10 places (from E1-S5 ranking), typical budget per person per day (from curated data).
- Shows a call-to-action "Plan my trip" → Epic 2.
- Page is SEO-friendly (SSR, meta tags, `vi` and `en` slugs).

### E1-S3 — Seed destinations and import places (CLI) (P0)

**As a** developer/curator **I want** to load destinations and a curated place list from files **so that** travellers have
high-quality data before the admin CMS exists.

**Acceptance criteria**
- A CLI command seeds destinations from a JSON file (upsert by slug).
- A CLI command bulk imports places from a curated CSV (name, google_place_id or query, category, tags, duration,
  best time of day, ticket price, avg spend, area, note, editorial boost).
- Rows with only a `query` are resolved with Google Text Search restricted to the destination's bounds → stores
  `google_place_id` + initial snapshot. Rows with a `google_place_id` fetch an initial snapshot via Place Details.
  Without a Google API key, places are imported with curated data only.
- Each place must have a valid category and at least one tag; invalid rows are reported and skipped.
- Import is idempotent (upsert by `google_place_id`, else by destination + name) and recomputes scores afterwards.

### E1-S4 — Google Places sync job (P0)

**As the** system **I want** to refresh Google data for places on a schedule **so that** ratings and hours are current and we stay within Google ToS.

**Acceptance criteria**
- A scheduled job refreshes each snapshot before `expires_at` (≤ 30 days) using Place Details with a fixed field mask (`rating,userRatingCount,regularOpeningHours,location,priceLevel,photos,businessStatus`).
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

## Deferred until Epic 8 (admin)

Moved out of the P0 traveller-first pass because they need authenticated admin/editor roles:

- **Admin place curation** (was in E1-S3): search Google Places from the back-office and import a result; edit curated
  fields, set `editorial_boost`, mark `hidden`, merge duplicates; audit log of who changed what.
- **Score breakdown page** (was in E1-S5): admin view of R, v, C, m, boost per place (data is already stored).
- **Review queue** (from E1-S4): list places with `needs_review` (e.g. closed permanently) and clear the flag.
- **Admin preview** of draft destinations (from E1-S1).
