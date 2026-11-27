# Epic 4 — Accommodation

> Status: DRAFT · Priority: P0 (recommend + deep links), P2 (partner API) · Depends on: Epic 1, Epic 2

## Goal

Recommend where to stay — the right **area**, **type** (hotel, homestay, villa, glamping…) and **room setup** for the
group's size and budget — and let users book through partner links.

## Scope

- **In:** curated accommodation list per destination, area guide, room-split suggestions for groups, deep links to Agoda / Traveloka / Booking / direct (phone/Zalo), cost in itinerary.
- **Out (MVP):** live availability and in-app booking (requires Agoda / Traveloka partner agreement — see README §3.4).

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
