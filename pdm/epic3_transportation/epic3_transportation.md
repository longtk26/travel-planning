# Epic 3 — Transportation

> Status: IN PROGRESS · Priority: P0 (info + deep links), P2 (in-app booking) · Depends on: Epic 1, Epic 2 · Traveller side of S1–S5 built; admin CRUD deferred to Epic 8 (see [Deferred](#deferred-until-epic-8-admin)), S6 not started

## Goal

Tell the user **how to get to the destination** and **how to get around once there**, including who to contact or hire,
indicative prices and timing, and plug the chosen options into the itinerary and cost estimate.

## Scope

- **Intercity:** sleeper bus / limousine (e.g. TP.HCM → Đà Lạt ~6–8 h), flights (to Liên Khương airport, DLI), train + bus combos.
- **Local:** motorbike rental, car with driver / private car hire, ride-hailing (Grab, Xanh SM, Be), taxi, walking, jeep/tour rentals.
- **In:** curated provider directory, recommendations by party size/budget, deep links, contact (phone/Zalo), price estimates.
- **Out (MVP):** in-app ticket purchase — no public self-serve API found for Vexere; Grab/Xanh SM have no third-party booking API.

## Key decisions / constraints

- **Curated routes, discovered rental shops.** Intercity routes, arrival points and transfers are a curated seed
  (`backend/seeds/transport.json`, 16 destinations × HCMC/Hà Nội). Small rental shops cannot be curated by hand without
  inventing them, so motorbike rental, car-with-driver and self-drive providers are **discovered on Google** (3 Text
  Search calls per destination per 25 days, same reservation and free-tier caps as places). Their Google name, phone
  and rating are cached ≤ 30 days; shops without a phone, hotels, dealers and garages are skipped.
- Curated nationwide operators (bus companies, airlines, railways, Vexere, Grab / Xanh SM / Be, Mai Linh / Vinasun)
  carry public hotlines and websites only. All seed data ships unverified, so the UI labels it "indicative" until an
  admin sets a verified date (Epic 8).
- The trip's transport choice lives on the trip (itinerary module), which reads the transport module through a port.
  The outbound route sets the day-1 arrival time and the arrival transfer the length of the arrival item; the return
  route sets the departure and a block for transfer + boarding (flight 90 min, train/ferry 30, bus 20). An existing
  itinerary is re-timed as a new version; a departure moved earlier is left for the validator to flag.
- Local transport: ride-hailing and taxis are priced per leg (configurable per-km rates and minimum fares); rented
  scooters and a car with driver per day (legs then cost nothing). Until the traveller picks, legs are priced as
  ride-hailing (taxi where no app operates), as in Epic 2.
- Ride-hailing deep links pass only the stop's **name**, never Google coordinates (Google content stays off
  third-party maps). Grab gets an app link with store fallback; Xanh SM and Be fall back to their websites.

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

---

## Implementation notes (traveller side, built)

- Backend module `transport` (`backend/app/modules/transport`): catalog and provider repositories, pure rules
  (`domain/rules`: arrival math, 90-day review flag, local recommendation and fares, discovery filter, Zalo links),
  public `GET /api/v1/destinations/:slug/transport`, CLI `seed-transport` and `discover-providers`. Port
  `ITransportCatalog` is used by the itinerary module; Google search goes through discovery's `IBusinessSearch`.
- Itinerary: `GET/PUT /api/v1/trips/:id/transport`, transport details on arrival/departure items, local mode on legs,
  intercity/local/transfer costs in the estimate, stale route choices dropped when origin or times change by hand.
- Frontend: public page `/<destination>/di-chuyen` (`/en/<slug>/transport`), trip page `/chuyen-di/<id>/di-chuyen`,
  transport card and header link on the trip page, ride-app buttons and fare disclaimer on legs.
- E3-S5's "hotel" end of the transfer is the town center until Epic 4 picks the stay.

## Deferred until Epic 8 (admin)

- **Admin CRUD** for providers, routes, arrival points and local prices with the "verified" badge and verified date
  (E3-S1, E3-S3). Data is seeded from JSON until then; the 90-day review flag already works from `verified_at`.
- Hiding or curating a Google-discovered rental shop (the `hidden` / `verified` columns exist).
