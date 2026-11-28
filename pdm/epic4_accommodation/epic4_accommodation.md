# Epic 4 — Accommodation

> Status: IN PROGRESS · Priority: P0 (recommend + deep links), P2 (partner API) · Depends on: Epic 1, Epic 2 · Traveller side of S1–S4 built; admin (S5) deferred to Epic 8 (see [Deferred](#deferred-until-epic-8-admin)), S6 not started

## Goal

Recommend where to stay — the right **area**, **type** (hotel, homestay, villa, glamping…) and **room setup** for the
group's size and budget — and let users book through partner links.

## Scope

- **In:** curated accommodation list per destination, area guide, room-split suggestions for groups, deep links to Agoda / Traveloka / Booking / direct (phone/Zalo), cost in itinerary.
- **Out (MVP):** live availability and in-app booking (requires Agoda / Traveloka partner agreement — see README §3.4).

## Key decisions / constraints

- **Areas are curated, places to stay are discovered on Google.** `backend/seeds/accommodation.json` holds 3–6 areas
  per destination (pros/cons, common types, typical double-room price per budget). Stays are found with one reserved
  Text Search per type (~6 calls per destination per 25 days), like places (Epic 1) and rental shops (Epic 3). Their
  Google content (name, location, phone, rating, price level) lives in a snapshot ≤ 30 days; only `google_place_id` is
  permanent. A stay's area is derived from the snapshot location when read, never stored.
- **Prices are estimates.** Google returns no room prices (and in a first Đà Lạt run, no price level either), so a
  stay's price is its area's typical price for the trip's budget, scaled by unit type (family room, dorm bed, whole
  villa…). The UI labels it "estimate"; a curated price or the traveller's booked price replaces it.
- **No photos in lists**: each Google photo is a billable call; cards link to the place on Google Maps instead.
- **Area fit (S1)** = straight-line km per day from the area centre to each day's first stop and back from its last.
- **The chosen stay's location never leaves memory**: it places check-in/out for legs and validation and is stripped
  before the itinerary is saved and before the trip is serialised (Google content).
- Choosing a stay pushes the day's later items only where the ride to/from the stay no longer fits (free time absorbs
  it, nothing moves earlier); days that still break a hard constraint are reported so the traveller can regenerate
  them. Generation places check-in after the ride to the stay and checks in before waiting hours for an evening stop.
- Booking links (S4) are partner search URLs with name, dates and guests, through a redirect that records the click;
  affiliate ids come from env (`AGODA_AFFILIATE_CID`, `BOOKING_AFFILIATE_AID`). Traveloka has no documented search
  parameters, so it opens its hotel page.

## Data model (draft)

- `accommodation`: id, destination_id, google_place_id?, name, type (hotel / homestay / villa / hostel / glamping / resort),
  area, price_min_vnd, price_max_vnd (per night per room/unit), capacity_per_unit, whole_unit (bool, e.g. villa),
  amenities (parking, breakfast, heater, view, BBQ…), check_in_time, check_out_time, booking_links {agoda, traveloka, booking, direct},
  phone, zalo, editorial_note, editorial_boost, hidden.

---

## Stories

### E4-S1 — Area guide (P0)

**As a** traveller **I want** to know which areas are good to stay in **so that** I'm close to what I plan to do.

**Acceptance criteria**
- Destination shows 3–6 areas (e.g. Đà Lạt: center/Hồ Xuân Hương, Đà Lạt market area, Trại Mát/outskirts for villas & views) with pros/cons and typical price.
- Itinerary suggests the area that minimises total travel time to its activities.

### E4-S2 — Accommodation recommendations (P0)

**As a** traveller **I want** a short list of suitable places to stay **so that** I can pick one quickly.

**Acceptance criteria**
- Filtered by budget level, party size, area, type, amenities; ranked with the same weighted rating as Epic 1 (+ editorial boost).
- Each card: photos, type, rating & review count, price per night, est. total for the group (units × nights), key amenities, check-in/out time.
- Top 3 recommended shown in the itinerary's accommodation block; user can change selection.

### E4-S3 — Room split for groups (P0)

**As a** group organiser **I want** a suggestion for how many rooms/units we need **so that** I can estimate cost and book correctly.

**Acceptance criteria**
- Given party size and accommodation capacity, compute units needed (e.g. 6 people → 3 double rooms or 1 villa for 8).
- Show cost per person for each option.
- Organiser can assign members to rooms (optional) — used by Epic 7 when splitting accommodation cost.

### E4-S4 — Booking links and direct contact (P0)

**As a** traveller **I want** to book the selected place easily **so that** I can secure my stay.

**Acceptance criteria**
- Buttons for available channels: Agoda, Traveloka, Booking.com, direct (call / Zalo with pre-filled message including dates and number of guests).
- Links carry affiliate parameters when we have an affiliate account; clicks are tracked.
- After booking, user can mark "Booked" and enter actual price → updates estimate and can be logged as an expense (Epic 7).

### E4-S5 — Admin accommodation management (P0)

**As an** admin **I want** to manage the accommodation list **so that** recommendations stay accurate.

**Acceptance criteria**
- CRUD, import from Google Places (same flow as E1-S3), price "last verified" date, hide/boost.

### E4-S6 — Live availability & price via partner API (P2)

**As a** traveller **I want** to see real availability and price for my dates **so that** I don't contact places that are full.

**Acceptance criteria**
- Integrate Agoda partner API or Traveloka Partners Network once a commercial agreement exists.
- Show live price for the trip dates; fall back to curated price range if unavailable.

---

## Implementation notes (traveller side, built)

- Backend module `accommodation` (`backend/app/modules/accommodation`): area/stay repositories, pure rules
  (`domain/rules`: classification, area assignment and ranking, price estimates, room splits, Bayesian ranking with
  fit, booking URLs), public `GET /api/v1/destinations/:slug/stays` and the tracked `GET /api/v1/stays/:id/book`, CLI
  `seed-areas` and `discover-stays`. Port `IStayCatalog` is used by the itinerary module; Google search goes through
  discovery's `IBusinessSearch`. Phone/Zalo helpers are shared in `backend/pkg/vnphone`.
- Itinerary: `GET/PUT /api/v1/trips/:id/stay` (choice, room split, booked + price paid), stay on check-in/out items,
  top 3 picks when none is chosen (shown in the check-in block), stay cost in the estimate.
- Frontend: public page `/<destination>/cho-o` (`/en/<slug>/stay`), trip page `/chuyen-di/<id>/cho-o`, stay card on
  the trip page, one-tap picks in the check-in block, direct booking request with dates and guests (copy, call, Zalo).
- Not built: assigning members to rooms (E4-S3, needs Epic 5 members; used by Epic 7), logging the booked price as an
  expense (Epic 7), amenity filters (Google discovery has no amenities; they arrive with admin curation).

## Deferred until Epic 8 (admin)

- **E4-S5 admin management**: CRUD, hide/boost, curated prices with "last verified" date (columns exist:
  `editorial_boost`, `hidden`, `price_*`, `verified_at`, `amenities`). The Google import already runs from the CLI.
