# Epic 2 — Itinerary Planning

> Status: DRAFT · Priority: P0 · Depends on: Epic 1 (place catalog), Epic 3/4 (transport & stay slots)

## Goal

Given a destination and trip parameters (e.g. **Đà Lạt, 2 days 1 night, 4 people, mid budget, likes cafés & nature**),
produce a **time-blocked itinerary** — what to do, where to go, when, how to move between stops, where to eat and sleep —
that is actually feasible (opening hours, travel time) and editable.

## Scope

- **In:** trip setup wizard, itinerary generation (templates + LLM + validator), timeline view, editing, regeneration,
  cost estimate, share/export.
- **Out:** real-time booking (Epic 3/4 handle deep links), offline mobile app.

## Key decisions / constraints

- **Hybrid generation** (see [README §3.2](../README.md#32-generating-the-itinerary)):
  candidates from Epic 1 → LLM proposes sequence → deterministic validator checks hard constraints → repair loop →
  fallback to curated template.
- Hard constraints: opening hours, travel time between stops (Routes/Distance Matrix, cached), meal windows
  (breakfast 6:30–9:00, lunch 11:00–13:30, dinner 17:30–20:30 — configurable), hotel check-in (~14:00) / check-out (~12:00),
  arrival/departure times from Epic 3, max active hours per day (pace setting).
- Soft preferences: interests, pace (relaxed / balanced / packed), budget level, must-visit places, avoid list.
- The itinerary is stored as structured data (not free text) so it can be edited, costed and validated.

## Data model (draft)

- `trip`: id, owner_id, group_id (Epic 5), destination_id, start_date, nights, days, origin_city, party_size,
  budget_level, pace, interests[], status (draft/planned/ongoing/completed).
- `itinerary_day`: trip_id, day_index, date.
- `itinerary_item`: day_id, start_time, end_time, type (activity / meal / transport / accommodation / free_time),
  place_id?, transport_option_id?, accommodation_id?, title, note, est_cost_per_person_vnd, est_cost_total_vnd,
  locked (bool — user pinned it), order.

---

## Stories

### E2-S1 — Trip setup wizard (P0)

**As a** traveller **I want** to enter my trip basics **so that** the plan fits me.

**Acceptance criteria**
- Steps: destination (pre-filled) → dates & duration preset (**1N, 2N1Đ, 3N2Đ, 4N3Đ**, or custom) → departure city (MVP: TP.HCM, Hà Nội, other) → party size → budget level (budget / mid / premium, with VND/person hint) → pace → interests → must-visit places (optional, from Epic 1).
- Values validated (party size 1–30, start date not in the past, nights = days − 1 unless custom).
- Draft is saved so the user can come back; anonymous users can create a draft, must log in to save/share.

### E2-S2 — Curated itinerary templates (P0)

**As an** editor **I want** to author proven itinerary templates **so that** users get a reliable plan even if AI generation fails.

**Acceptance criteria**
- Admin can create templates per destination + duration (e.g. "Đà Lạt 2N1Đ — Classic", "Đà Lạt 2N1Đ — Chill cafés") with ordered items referencing places, default times, and notes.
- Templates are validated by the same validator (E2-S4) before publishing.
- At least 2 templates for Đà Lạt 2N1Đ and 1 for 3N2Đ at launch.

### E2-S3 — Generate itinerary (P0)

**As a** traveller **I want** the app to generate a detailed day-by-day plan **so that** I don't have to research everything.

**Acceptance criteria**
- Generates N days with time blocks from arrival to departure, including: activities, 3 meals/day (+ optional cafés), transport legs between stops (mode + est. time + est. cost), accommodation block (check-in/out).
- Day 1 starts after arrival time; last day ends before departure (from Epic 3 selection or defaults, e.g. arrive 6:00 by sleeper bus).
- Uses only published, non-hidden places from Epic 1; must-visit places are included or the user is told why not (e.g. closed that day).
- Each item has a short "why" note (e.g. "best at sunrise", "famous for bánh căn").
- Generation completes in < 20 s p95; progress indicator shown; on failure or timeout falls back to the best-matching template.
- LLM prompt/response are logged (without PII) for quality review; token cost tracked per generation.

### E2-S4 — Itinerary validator (P0)

**As the** system **I want** to validate every itinerary against hard constraints **so that** users never get an impossible plan.

**Acceptance criteria**
- Checks: place open during the block; travel time between consecutive stops fits the gap (+ buffer, default 15 min); meals inside meal windows; no overlap; day length ≤ pace limit; check-in/out respected.
- Returns structured violations; generator repairs (max 2 rounds) then falls back.
- Travel times come from a routing provider and are cached per (origin, destination, mode, time-bucket).
- Unit tests with fixture places (closed Monday, 2-hour travel, etc.).

### E2-S5 — Timeline view (P0)

**As a** traveller **I want** a clear timeline of my trip **so that** I know what to do at each moment.

**Acceptance criteria**
- Day tabs; each item shows time, title, place, duration, transport to next stop, estimated cost.
- Map view per day with the route between stops.
- "Navigate" on each item opens Google Maps directions (deep link).
- Mobile-first layout (most use is on phone during the trip).

### E2-S6 — Edit itinerary (P0)

**As a** traveller **I want** to change the plan **so that** it matches what my group wants.

**Acceptance criteria**
- Add place (from catalog or search), remove, reorder (drag & drop), change times, add custom item (free text + optional location).
- Lock items so regeneration keeps them.
- Validator runs on every change; violations shown inline as warnings (user may keep them).
- Undo last change; version history (last 20 versions).
- In a group trip, edits are visible to all members in near real time (Epic 5).

### E2-S7 — Regenerate / swap (P1)

**As a** traveller **I want** to regenerate a day or swap one item **so that** I can explore alternatives quickly.

**Acceptance criteria**
- "Swap" on an item suggests 3 alternatives of same type, nearby, fitting the time slot.
- "Regenerate day" keeps locked items and rebuilds the rest.
- "Rainy-day plan" variant replaces outdoor items with `rainy-day-ok` places (uses E1-S9 when available).

### E2-S8 — Trip cost estimate (P0)

**As a** traveller **I want** an estimated total and per-person cost **so that** the group can agree on a budget before going.

**Acceptance criteria**
- Breakdown: transport (intercity + local), accommodation, food, tickets, other; total and per person.
- Uses curated prices (tickets, avg spend) and selected transport/stay options; shows ranges where uncertain.
- The estimate can be used as the suggested contribution amount for the group fund (Epic 6).

### E2-S9 — Share and export (P1)

**As a** traveller **I want** to share my plan **so that** friends can see it even without an account.

**Acceptance criteria**
- Public read-only link (toggle on/off); OG preview image.
- Export to PDF and to calendar (.ics) with one event per item.
- Copy as text formatted for Zalo/Messenger.

### E2-S10 — On-trip mode (P2)

**As a** traveller **during** the trip **I want** to see "now / next" **so that** I can follow the plan easily.

**Acceptance criteria**
- Highlights the current and next item based on device time; one-tap navigate; mark item done/skipped.
- Running late → offer to shift remaining items of the day.
