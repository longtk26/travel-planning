# Epic 1 — Destination Discovery

> Status: IN PROGRESS · Priority: P0 · 16 destinations, places discovered from Google · Traveller side first; admin curation deferred until Epic 8 (see [Deferred](#deferred-until-epic-8-admin))

## Goal

Let a user pick one of Vietnam's popular destinations (MVP: **16 destinations**, from Hà Nội to Phú Quốc) and browse the
best places there (attractions, food, cafés, viewpoints, markets, nightlife, nature), ranked by trustworthy signals
(Google Maps rating + review count, optional editorial curation), so the itinerary engine (Epic 2) has good candidates.

## Scope

- **In:** destination catalog, place (POI) catalog per destination, Google Places sync, ranking, filters, place detail page.
- **Out:** user-generated reviews (later), curated content outside Vietnam (places on request only, E1-S12).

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

### E1-S11 — Find any place in Vietnam and plan it (P0) ✅

**As a** traveller **I want** to search any place in Vietnam on a map **so that** I can see what to do there and plan a
trip, even when it is not one of the curated destinations.

**Acceptance criteria**
- The homepage has "Bạn muốn đi đâu?": a search box and a Google map (Maps Embed, free). Typing a place moves the map
  there and offers **Xem địa điểm** and **Lên lịch trình**.
- Curated or already-prepared destinations match by name without calling Google; a landmark inside a destination
  leads to it (Hồ Gươm → Hà Nội); the whole country is refused as too broad.
- Anything else is looked up with Google Geocoding (Vietnam only, reserved call, ≤ 30-day cache). A place not in the
  notebook can be requested by a signed-in traveller: places only (7 Text Search calls), prepared in the background in
  about a minute behind a "preparing" screen, then the traveller lands on its places or the planner.
- Requested destinations have no stays, transport, template, weather, budget or photo; trips to them hide those parts.
  Capped at 50 a month and 5 per traveller a day; off the homepage grid and out of scheduled jobs (refreshed on use).
- Built 2026-11-29: see "Destinations on request" below and `backend/README.md`.

### E1-S12 — Destinations outside Vietnam (P1) ✅

**As a** traveller **I want** to search places abroad (e.g. Bangkok, Singapore) **so that** I can see places and get a
basic itinerary there too, the same way as E1-S11.

**Acceptance criteria**
- The Geocoding lookup is no longer restricted to Vietnam; each requested destination stores its **country** (ISO code)
  and **time zone** (from Google's UTC offset or a lookup by country).
- Place discovery works abroad: the Text Search region code follows the destination's country (results are already
  fenced to the destination's area); consider English query terms outside Vietnam.
- Itinerary times and opening hours stay local (already consistent); **"open now"** uses the destination's time zone
  instead of Asia/Ho_Chi_Minh.
- The **cost estimate is hidden** for destinations outside Vietnam (our price levels are Vietnamese, in VND) until
  per-country prices exist; group cost notes and settling up are unchanged (friends pay each other back in VND).
- Copy is neutral: the finder's placeholder and hints no longer say Vietnam only; "not found" no longer says "ở Việt
  Nam".
- Same caps as E1-S11 (each destination = 7 Text Search calls). Mainland China is expected to work poorly (Google is
  blocked there and its data is thin): show a note when a result is in China.
- Out of scope: curated content, stays, transport and photos for foreign destinations; per-country currencies.
- Context (2026-11-29): dropping the restriction alone is small; the time-zone and cost points above are what keep
  foreign trips correct. See `pdm/README.md` §4 for the wider "other countries" discussion.
- Built 2026-11-30: see "Destinations outside Vietnam" below and `backend/README.md`.

### E1-S13 — Find my requested destinations again (P1) ✅

**As a** signed-in traveller **I want** the places I asked for or opened to be on the homepage **so that** I can get back
to them without searching again (they are not in the curated grid).

**Acceptance criteria**
- Under the finder, signed-in travellers see **"Điểm đến của bạn"**: up to 8 requested destinations they asked for or
  opened, last opened first, with the province/country and the number of places, "preparing" (updates by itself) or
  "couldn't be prepared". Nothing is shown signed out or without any.
- Every traveller who asks for a place gets it on their list, not only the first one to request it; opening its
  overview, places or planning page also counts. Curated destinations are not recorded (they are in the grid).
- The list is personal data: only its owner sees it, entries can be removed (with undo) and it is deleted with the
  account. **Searches are never stored.**
- Showing the list makes no Google call and does not count as a view; only opening a destination can refresh it.
- Out of scope: a public row of popular requested places, and requested places in the grid (see below).
- Built 2026-11-30: see "Requested destinations on the homepage" below and `backend/README.md`.

---

## Destinations on request (2026-11-29)

- Travellers can look up **any place in Vietnam** from the homepage ("Bạn muốn đi đâu?", with a Google map). Known
  destinations open directly; a landmark inside one of them (Hồ Gươm → Hà Nội) leads there; anything else is found
  with the Google **Geocoding API** (≤ 30-day cache, separate free quota of 10,000 calls/month).
- A place not in the notebook can be **requested** (Google sign-in): it becomes a destination with **places only**
  (7 Text Search calls), prepared in the background in about a minute, then the traveller lands on its places or the
  planner. No curated stays, transport, templates, weather, budget or photo; itineraries come from the rule-based
  planner (or the LLM when configured). Capped at 50 new destinations a month and 5 per traveller a day.
- Requested destinations stay off the homepage grid and out of scheduled jobs; they are refreshed when used. Their
  coordinates are Google content: refreshed by place id before 30 days. Popular ones are candidates for curation.

## Destinations outside Vietnam (2026-11-30)

- **Search:** Geocoding is biased to Vietnam instead of restricted to it. A name matches a foreign destination in the
  notebook only when it is the whole name ("York" is not New York); other scripts (東京) are searched as typed. A
  landmark leads to a destination only in the same country (Johor Bahru is not in Singapore).
- **Too broad:** countries and continents, and abroad any area over 400 km across (California). City-states (a country
  under 100 km across: Singapore, Monaco) are fine.
- **Time zone:** our own lookup (IANA `zone.tab`, by country and position) is stored for good; Google's `timeZone`
  (same Text Search call, no extra cost) overrides it for at most 30 days, like all Google content. An IANA zone is
  used rather than a UTC offset, which would be an hour off after a daylight-saving change. Once Google's answer has
  expired (nobody looked at the destination for a month), a place near a zone border can be an hour off until it is
  viewed again and refreshed (Nashville: our lookup says Eastern, Google says Central).
- **Prices:** no cost estimate, ride fares, ride apps, taxis or transport page outside Vietnam; legs are estimated by
  car. Amounts the traveller enters, group cost notes and settling up are unchanged.
- **Maps** keep `region=VN` everywhere: it decides how Google draws disputed borders, so it must not follow the
  destination's country. Text Search's `regionCode` does follow it.
- Not checked against the live Google APIs yet: result quality of the English queries abroad.

## Requested destinations on the homepage (2026-11-30)

- Three levels were considered. (1) **The traveller's own list**: built (E1-S13). (2) **A public row** of places other
  people searched for: not now. (3) **The main grid** stays the curated destinations: requested ones have no photo,
  season, stays or transport; a popular one joins it once someone curates it (Epic 8).
- Why not the public row yet: Text Search is capped at 950 calls/month. The 16 curated destinations need about 307 and
  50 new requested places 350, which leaves about 290, or 41 refreshes of older requested places (7 calls each, when
  viewed and over 25 days old). Public links could use that up and block the curated refreshes too, so requested places
  need their own refresh budget first. It would also need a minimum number of places and of interested travellers, and
  must never show who searched.
- Searches are not stored per traveller: they are personal, often typos, and Google's results may only be kept 30 days.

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
