# Travel Planning — Product Definition (PDM)

> Status: **DRAFT for review** · Created 2026-11-26 · Scope: Vietnam destinations, MVP = 16 popular destinations (places discovered from Google Maps)

## 1. Product vision

A web app where a user (or a group of friends) picks a destination in Vietnam and gets a **ready-to-follow trip plan**:
a time-blocked itinerary (e.g. 2 days 1 night), how to get there and get around, where to stay — and, for groups, a
**shared cost book**: note what was really spent at each place, get **a bill for each person**, and pay each other back
with bank QRs that have the amount filled in. The app never holds money.

## 2. Epics

| # | Epic | Summary | MVP? |
|---|------|---------|------|
| 1 | [Destination Discovery](epic1_destination_discovery/epic1_destination_discovery.md) | Pick a destination; place catalog + ranking from Google Maps ratings | ✅ |
| 2 | [Itinerary Planning](epic2_itinerary_planning/epic2_itinerary_planning.md) | Generate time-blocked plan (2N1Đ, 3N2Đ…), edit, estimate cost | ✅ |
| 3 | [Transportation](epic3_transportation/epic3_transportation.md) | Intercity (bus/limousine, flight, train) + local (motorbike, car, taxi) | ✅ (info + deep links) |
| 4 | [Accommodation](epic4_accommodation/epic4_accommodation.md) | Recommend stays by area/budget/group size; booking via partners | ✅ (info + deep links) |
| 5 | [Group Trip](epic5_group_trip/epic5_group_trip.md) | Create group, invite members, roles, shared plan | ✅ |
| 6 | ~~[Group Fund (SePay)](epic6_group_fund_sepay/epic6_group_fund_sepay.md)~~ | **Cut 2026-11-28**: replaced by settling up with members' own bank QRs (Epic 7) | ❌ |
| 7 | [Settle Up](epic7_expense_settlement/epic7_expense_settlement.md) | Who pays whom, VietQR with amount filled in, confirmations; bank details per trip only | ✅ |
| 8 | [Platform Foundation](epic8_platform_foundation/epic8_platform_foundation.md) | Auth, admin CMS, notifications, i18n, observability | ✅ (partial) |

Suggested build order: **8 (auth only) → 1 → 2 → 5 → 7 → 3 → 4**, then remaining items of 8 (Epic 6 was cut).

Story ID convention: `E{epic}-S{n}`. Priority: **P0** = MVP must-have, **P1** = MVP nice-to-have, **P2** = later.

## 3. Research summary (key findings driving the design)

### 3.1 Choosing places — can we use Google Maps ratings?

**Yes, via Google Places API (New)**, with constraints:

- `places:searchText` / `searchNearby` / Place Details return `rating` and `userRatingCount`, plus `regularOpeningHours`,
  `priceLevel`, `types`, `location`, photos. `searchText` supports a `minRating` filter (0–5, step 0.5).
- **Cost:** `rating` / `userRatingCount` sit in a higher-priced SKU tier (docs list them under Enterprise for Text Search).
  We must use tight **field masks** and cache aggressively within ToS. Verify current prices on the pricing page before build.
- **Terms of Service (important for architecture):**
  - `place_id` **may be stored indefinitely** → it's our primary key to Google.
  - Other Google content (rating, lat/lng, hours…) may only be **cached up to 30 days**, then refreshed or deleted.
  - Google Places content generally must not be displayed on a non-Google map, and needs Google attribution.
    → If we want a cheaper Vietnamese map (Goong / VietMap / TrackAsia), we must keep Google-sourced content off it,
    or use Google Maps for display. **Decision needed** (see open questions).
- **Ranking — don't sort by raw stars.** A 5.0★ place with 3 reviews must not beat a 4.6★ place with 12,000 reviews.
  Use a **Bayesian weighted rating** (same idea as IMDb / Algolia):

  ```
  score = (v / (v + m)) * R  +  (m / (v + m)) * C
    R = place rating, v = userRatingCount
    C = mean rating of places in the same destination + category
    m = confidence threshold (e.g. 60th–75th percentile of review counts in that category)
  ```

  Final ranking = weighted rating × fit to user interests × seasonality/open-now × editorial boost/penalty.
- **Fake reviews are common** in Vietnam tourism. Mitigation: editorial curation layer (admin can pin, hide, tag),
  minimum review count, outlier flags (very high rating with sudden review spikes).
- **Recommended approach: hybrid.** Curated seed list per destination (admin-maintained, our own data: description,
  tags, suggested duration, best time of day, ticket price) + Google data refreshed ≤30 days for rating, hours, location.
- Vietnamese alternatives: **Goong** (claims Google-compatible API; independent reviews say POI richness is weaker),
  **VietMap**, **TrackAsia** — candidates for routing/geocoding cost reduction, not for ratings.

### 3.2 Generating the itinerary

Research (Google Research "Optimizing LLM-based trip planning", ROAM, TRIP-PAL, Vaiage) agrees: **LLM-only planners
violate hard constraints** (opening hours, travel time). Recommended architecture:

1. **Retrieve** candidate places (ranked catalog, Epic 1).
2. **LLM proposes** a plan that handles soft preferences (vibe, pace, "chill", "check-in sống ảo"…).
3. **Deterministic validator/optimizer** enforces hard constraints: opening hours, travel time (Routes / Distance Matrix),
   meal windows, check-in/check-out times, sunrise/sunset spots, day length.
4. Repair loop if invalid; fall back to **curated templates** (e.g. "Đà Lạt 2N1Đ classic") when generation fails.

### 3.3 Group fund with SePay (researched; Epic 6 cut on 2026-11-28)

> Outcome: we do **not** run a fund. Members pay each other directly; each shares their bank QR for the trip, and we
> draw a VietQR (NAPAS EMVCo payload, built in our backend) per transfer with the amount and memo filled in. The legal
> point below still holds: the app never holds or moves money. Bank details are personal data (Decree 13/2023): kept
> for the trip only and deleted once settled or 30 days after.

- SePay links a **real bank account** and pushes a **webhook for each transaction** (amount, content/memo, reference,
  account, sub-account/VA). It has a test mode that can simulate transactions.
- **VietQR** links (`qr.sepay.vn/img?acc=…&bank=…&amount=…&des=…`) let each member pay with a pre-filled amount and
  memo code (e.g. `TP8K2 MEM03`) → we match the payment to member + trip automatically.
- **SePay OAuth2** (Authorization Code flow, scopes such as `bank-account:read`, `transaction:read`, `webhook:write`)
  lets our app access a **user's own** SePay account → the treasurer connects their account and we register the webhook.
- **Legal:** Under **Decree 52/2024/ND-CP**, holding/moving other people's money (e-wallet, payment collection) requires an
  SBV intermediary-payment license (high charter capital). ⇒ **Our app must never hold funds.** Money stays in the
  treasurer's own bank account; we only **read** transactions and keep the ledger.
- Outgoing (money-out) transactions: SePay reports them only where the bank supports it → expenses must also support
  manual entry.

### 3.4 Transportation & accommodation

- No public self-serve API found for **Vexere** (bus tickets) → MVP: curated operator list + deep links / phone/Zalo.
- **Agoda** (affiliate CPS + partner API after commercial agreement) and **Traveloka Partners Network** (Vietnam inventory,
  API via partnership) are viable for hotels later. MVP: curated stays + affiliate deep links.
- Grab / Xanh SM have no public booking API for third parties → deep link to app + price estimates.

## 4. Open questions for review

1. **Map provider:** Google Maps for display (simplest ToS-wise, higher cost) vs. Goong/VietMap for maps and Google only for data (need to keep Google content off non-Google maps)?
2. ~~**Treasurer model:** group fund in the treasurer's own bank account via SePay?~~ **Decided 2026-11-28: no fund and no SePay**; members settle with their own bank QRs (Epic 7).
3. **LLM provider** for itinerary generation and budget per plan generation.
4. ~~**Auth:** Google + phone OTP? Zalo login (very common in VN)?~~ **Decided 2026-11-28: Google accounts only.**
5. **Monetisation:** affiliate commissions (hotels/transport), premium plans, or free?
6. MVP origin cities: HCMC + Hà Nội only?

## 5. Sources

- Google Places API (New) — [Text Search](https://developers.google.com/maps/documentation/places/web-service/text-search), [searchText reference](https://developers.google.com/maps/documentation/places/web-service/reference/rest/v1/places/searchText), [Place Data Fields](https://developers.google.com/maps/documentation/places/web-service/data-fields)
- Google Maps Platform [Service Specific Terms](https://cloud.google.com/maps-platform/terms/maps-service-terms) (caching: place_id vs 30-day content)
- Bayesian average — [Algolia guide](https://www.algolia.com/doc/guides/managing-results/must-do/custom-ranking/how-to/bayesian-average/), [Evan Miller: Ranking items with star ratings](https://www.evanmiller.org/ranking-items-with-star-ratings.html)
- LLM trip planning — [Google Research blog](https://research.google/blog/optimizing-llm-based-trip-planning/), [ROAM](https://arxiv.org/pdf/2611.09407), [TRIP-PAL](https://www.arxiv.org/pdf/2406.10196), [Vaiage](https://www.arxiv.org/pdf/2505.10922)
- SePay — [Webhooks](https://developer.sepay.vn/en/sepay-webhooks), [OAuth2 overview](https://developer.sepay.vn/en/sepay-oauth2/tong-quan), [OAuth2 transactions](https://developer.sepay.vn/en/sepay-oauth2/giao-dich), [Webhooks API](https://developer.sepay.vn/en/oauth2-webhooks), [QR payment page](https://developer.sepay.vn/en/sepay-webhooks/tao-qr-va-form-thanh-toan), [Test mode](https://developer.sepay.vn/en/tien-ich-khac/test-mode/mo-phong-giao-dich)
- Decree 52/2024/ND-CP — [Baker McKenzie](https://insightplus.bakermckenzie.com/bm/dispute-resolution/vietnam-new-decree-on-cashless-payments), [Tilleke & Gibbins](https://www.tilleke.com/insights/vietnams-new-decree-on-non-cash-payments/16/)
- Maps in Vietnam — [Goong](https://goong.io/en/), [VietMap](https://maps.vietmap.vn/docs), [TrackAsia comparison](https://track-asia.com/en/news/news/top-10-maps-api-providers-for-vietnam-international-local-options)
- Partners — [Agoda developer FAQ](https://developer.pps.agoda.com/docs/faq), [Traveloka Partners Network](https://www.travelokapartnersnetwork.com/solutions/)
