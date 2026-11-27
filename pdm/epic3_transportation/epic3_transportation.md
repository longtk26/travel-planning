# Epic 3 — Transportation

> Status: DRAFT · Priority: P0 (info + deep links), P2 (in-app booking) · Depends on: Epic 1, Epic 2

## Goal

Tell the user **how to get to the destination** and **how to get around once there**, including who to contact or hire,
indicative prices and timing, and plug the chosen options into the itinerary and cost estimate.

## Scope

- **Intercity:** sleeper bus / limousine (e.g. TP.HCM → Đà Lạt ~6–8 h), flights (to Liên Khương airport, DLI), train + bus combos.
- **Local:** motorbike rental, car with driver / private car hire, ride-hailing (Grab, Xanh SM, Be), taxi, walking, jeep/tour rentals.
- **In:** curated provider directory, recommendations by party size/budget, deep links, contact (phone/Zalo), price estimates.
- **Out (MVP):** in-app ticket purchase — no public self-serve API found for Vexere; Grab/Xanh SM have no third-party booking API.

## Data model (draft)

- `transport_provider`: id, destination_id?, type (bus_operator / airline / motorbike_rental / car_rental / car_with_driver / taxi / ride_hailing),
  name, phone, zalo, website, booking_url / deep_link template, google_place_id?, rating snapshot, notes, verified (bool).
- `transport_route` (intercity): origin_city, destination_id, mode, provider_id?, typical_departures[], duration_min,
  price_min_vnd, price_max_vnd, pickup/drop-off points, notes.
- `local_transport_option`: destination_id, mode, provider_id?, price_unit (per day / per km / per trip),
  price_min_vnd, price_max_vnd, capacity, requirements (e.g. driving licence for motorbike).

---

## Stories

### E3-S1 — Intercity transport options (P0)

**As a** traveller **I want** to see ways to travel from my city to the destination **so that** I can choose the best one.

**Acceptance criteria**
- For the trip's origin city, list options by mode: duration, typical departure times, price range per person, pros/cons (e.g. "overnight bus saves a hotel night").
- Each option shows recommended operators with contact (phone/Zalo) and booking link (operator site, Vexere/airline deep link).
- Selected option sets arrival/departure times in the itinerary (Epic 2) and its cost in the estimate.
- Options and prices are curated by admin with a "last verified" date; options older than 90 days flagged for review.

### E3-S2 — Local transport recommendation (P0)

**As a** traveller **I want** a recommendation for getting around **so that** I know whether to rent motorbikes, hire a car, or use Grab.

**Acceptance criteria**
- Rule-based suggestion using party size, budget, pace and itinerary distances (e.g. 2–4 people budget → motorbikes; 5–7 people → 7-seat car with driver; 8+ → 16-seat van).
- Shows estimated total cost for the trip for each option and per person.
- Warnings where relevant (motorbike requires licence and helmet; steep/foggy passes; rainy season).
- User choice updates transport legs and costs in the itinerary.

### E3-S3 — Rental provider directory (P0)

**As a** traveller **I want** a list of trusted rental providers **so that** I can contact and hire one quickly.

**Acceptance criteria**
- List of motorbike/car rental and car-with-driver providers per destination: name, price range, rating (Google, if linked), phone, Zalo (`zalo.me/<phone>` link), delivery to hotel (yes/no), deposit requirements.
- One-tap call / open Zalo / copy a pre-filled message ("Hi, I'd like to rent 2 motorbikes in Đà Lạt from 14/12 to 15/12…").
- Admin CRUD for providers with "verified" badge.

### E3-S4 — Ride-hailing deep links and estimates (P1)

**As a** traveller **I want** to open Grab/Xanh SM from a leg in my itinerary **so that** I can book a ride fast.

**Acceptance criteria**
- Each transport leg with mode ride_hailing shows estimated fare range (based on distance and configurable per-km rates) and buttons to open the Grab / Xanh SM / Be app (deep link or store link if not installed).
- Disclaimer that the price is an estimate.

### E3-S5 — Airport / bus station transfer (P1)

**As a** traveller **I want** guidance from arrival point to my hotel **so that** I'm not stuck on arrival.

**Acceptance criteria**
- For the selected arrival point (Liên Khương airport, Đà Lạt bus station, limousine drop-off), show options: shuttle bus, taxi, Grab, hotel pickup, with time and price.
- Automatically inserted as the first leg of Day 1.

### E3-S6 — Booking partner integration (P2)

**As a** business **I want** in-app booking or affiliate tracking with transport partners **so that** users can book without leaving and we earn commission.

**Acceptance criteria**
- Investigate and sign partnership with Vexere (or operators directly) for API/affiliate.
- Affiliate-tagged links track clicks and conversions where the partner supports it.
