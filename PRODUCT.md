# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

- **Primary users:** Vietnamese travellers and friend groups (2–10 people, commonly departing from HCMC or Hà Nội) planning weekend or short-break trips (2N1Đ, 3N2Đ) across Vietnam.
- **Secondary users:** English-speaking visitors exploring Vietnam destinations with trustworthy local ratings, opening hours, and realistic VND budgets.
- **Core job:** Go from *"Cuối tuần này đi đâu?"* ("Where to this weekend?") to a realistic, time-blocked trip plan and a transparent, drama-free shared group fund without juggling Google Maps lists, Zalo polls, and manual spreadsheets.

## Product Purpose

**Đi Đâu** is a bilingual (`vi` / `en`) Vietnam travel planning web app that turns destination discovery into ready-to-follow itineraries and transparent group finances. Full epic specs live in [pdm/README.md](pdm/README.md).

Success means a solo traveller or group can:
1. Pick a destination in Vietnam backed by curated local knowledge and Bayesian-ranked Google Maps ratings.
2. Generate and adjust a realistic time-blocked itinerary (respecting opening hours, travel time, and meal/sunrise windows) with transport and accommodation guidance.
3. Run a shared group fund linked to the treasurer's own Vietnamese bank account via SePay VietQR so every contribution and expense is reconciled automatically and every member knows exactly what they spent.

## Positioning

Unlike generic travel directories or static blog itineraries, **Đi Đâu** pairs **constraint-validated Vietnam itineraries** (hybrid LLM + deterministic schedule validator + curated seed data) with a **non-custodial, real-bank group fund** (SePay webhooks + VietQR pre-filled memo codes) built specifically for how Vietnamese friend groups actually travel and split costs in VND.

## Operating Context

- **Real usage scenes:** Group chat planning on desktop or mobile before a weekend trip; on-the-go place checking (open now, nearby, price in VND) during the trip; post-trip expense settlement.
- **Bilingual URLs & SEO:** Vietnamese default (`/` and `/<slug>`) and English (`/en` and `/en/<slug-en>`), with canonical slugs and diacritic-insensitive search (`"da lat"` matches `"Đà Lạt"`).
- **Currency convention:** All monetary figures are formatted in Vietnamese Đồng (`1.250.000 ₫` or compact `100k ₫`) regardless of UI language.

## Capabilities and Constraints

### Shipped (Epic 1 — Destination Discovery)
- 16 seeded Vietnam destinations (`ha-noi`, `ha-long`, `da-nang`, `hoi-an`, `da-lat`, `phu-quoc`, `tp-ho-chi-minh`, `sa-pa`, `ninh-binh`, `hue`, `nha-trang`, `quy-nhon`, `mui-ne`, `phong-nha`, `can-tho`, `vung-tau`).
- Diacritic-insensitive live destination search, region and in-season filtering.
- Destination overview (best months, daily budget estimate, 12-month weather, Bayesian-ranked top places, neighborhood guides).
- Place browser with category, tag, open-now, price-ceiling filters, sorting (`score`, `price`, `distance`), infinite pagination, and shareable URL filter state.
- Place detail page with on-demand photo gallery, editorial field note, opening hours, Google Maps embed, and attribution.

### Planned (Epics 2–8, see `pdm/`)
- **Epic 2:** Time-blocked itinerary generation & editing (`2N1Đ`, `3N2Đ`) with deterministic constraint validation.
- **Epic 3 & 4:** Intercity/local transport & accommodation recommendations with curated info and partner deep links.
- **Epic 5:** Collaborative group trips (invites, roles, shared itinerary).
- **Epic 6 & 7:** SePay OAuth2 bank-account linking, VietQR contribution codes (`TP8K2 MEM03`), webhook auto-reconciliation, expense logging/splitting, and settlement.
- **Epic 8:** Auth, admin CMS, notifications, observability.

### Hard Constraints
- **Decree 52/2024/ND-CP (Vietnam):** Đi Đâu must **never** hold or custody user funds. Money stays in the treasurer's own bank account; the app only reads transactions via SePay and maintains the ledger.
- **Google Maps Platform ToS & Billing:**
  - `place_id` may be stored indefinitely; other Google content (ratings, hours, coordinates) may be cached at most 30 days.
  - Google Places ratings/hours must carry visible Google attribution and must not be plotted on non-Google map tiles.
  - Every Google Photo render is a billable request: load only the primary photo on initial page view; load additional photos only when requested by the visitor.
- **Bayesian ranking:** Never sort places by raw star average alone; confidence-weight ratings against category review-count thresholds and support editorial curation against fake reviews.

### Explicitly Open Product Decisions (from `pdm/README.md`)
- Map provider split for upcoming map browse views (Google Maps display vs. Vietnamese tile provider without Google-sourced overlays).
- Auth providers (Google + phone OTP vs. Zalo login).
- LLM provider and per-plan budget for Epic 2 itinerary generation.
- Monetisation model (affiliate commissions, premium, or free).
- MVP origin cities for transport estimates (HCMC + Hà Nội first).

## Brand Commitments

- **Name:** `Đi Đâu` (Vietnamese for *"Where to go?"*), used identically in both Vietnamese and English locales.
- **Logo mark:** Geometric Vietnamese **Đ** fused with a two-stop route pin inside a travel-stamp square (`frontend/src/app/icon.svg`, `frontend/src/components/BrandMark.tsx`).
- **Voice:** Practical, warm, honest, and concise — like a well-travelled friend sharing verified notes, never tourist-brochure hype or invented claims.

## Evidence on Hand

- **Seed data:** 16 Vietnam destinations in `backend/seeds/destinations.json` (`hero_image_url` is currently empty for all 16, so pages must look intentional without hero photography and upgrade cleanly once curated photos are added).
- **Live place data:** Google Places (New) discovery pipeline implemented in `backend/app/modules/discovery/`.
- **Absences not to fabricate:** Do not invent user counts, testimonials, partner endorsements, live hotel/bus pricing, or claim upcoming features (itinerary builder, SePay fund) are live before they ship.

## Product Principles

1. **Honest utility over brochure fluff.** Opening hours, real budgets in VND, rainfall, and trustworthy review counts beat vague superlatives.
2. **Vietnamese-first bilingual craft.** Diacritics, VND formatting, Vietnamese place names, and regional seasons are primary — English is a first-class companion, never an afterthought.
3. **One coherent tool from dream to settlement.** Discovery, time-blocked scheduling, and SePay group accounting must feel like one continuous trip notebook, not bolted-on modules.
4. **Respect API & legal boundaries by design.** Never custody funds, always attribute Google data, and never waste billable photo/API calls.

## Accessibility & Inclusion

- Target WCAG AA contrast across both light and dark themes.
- Full keyboard navigation, visible focus rings, semantic landmarks, `tabular-nums` for numerical comparisons, and `prefers-reduced-motion` support.
- Responsive mobile-first usability for travellers checking places on phones while on the road.
