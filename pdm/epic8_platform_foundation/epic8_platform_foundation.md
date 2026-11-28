# Epic 8 — Platform Foundation

> Status: DRAFT · Priority: P0 (auth, admin, i18n basics), P1/P2 rest · Blocks: all other epics

## Goal

Provide the cross-cutting platform: accounts & authentication, admin/CMS for curators, notifications, localisation,
observability, cost controls and compliance.

## Assumed stack (to confirm)

Repo already contains agent skills for **Go + Gin** (backend) and **Next.js** (frontend) → assume Gin REST API + PostgreSQL,
Next.js (SSR for SEO pages), background worker for sync jobs, Redis for cache/queues if needed (no webhooks since Epic 6 was cut). To be finalised in a tech design.

---

## Stories

### E8-S1 — Sign up / log in (P0)

**As a** user **I want** to create an account easily **so that** I can save trips and join groups.

**Acceptance criteria**
- **Google sign-in only** (decided 2026-11-28, README open question 4). No email magic link, phone OTP or Zalo login.
- Session handling with secure, httpOnly cookies; refresh token rotation.
- Anonymous drafts (E2-S1) are attached to the account after login.

### E8-S2 — User profile (P0)

**As a** user **I want** a profile **so that** group members recognise me and can pay me back.

**Acceptance criteria**
- Display name, avatar, phone (optional), language, payout bank account (E7-S6), notification preferences.
- Delete account: personal data removed/anonymised; ledger entries kept as "Former member" for group integrity.

### E8-S3 — Admin / CMS (P0)

**As an** admin **I want** a back-office **so that** I can manage destinations, places, templates, providers and accommodations.

**Acceptance criteria**
- Role-based access: admin, editor (content only), support (read-only + user lookup).
- Screens for Epics 1, 2 (templates), 3, 4 content; Google API usage dashboard; flagged-place queue.
- Audit log of all admin changes.

### E8-S4 — Localisation (P0)

**As a** user **I want** the app in Vietnamese or English **so that** I can use it comfortably.

**Acceptance criteria**
- UI strings in `vi` (default) and `en`; content fields have `_vi` / `_en` variants with fallback to `vi`.
- Currency VND formatted `1.250.000 ₫`; dates `dd/MM/yyyy`; timezone Asia/Ho_Chi_Minh.
- Search is diacritic-insensitive (E1-S1).

### E8-S5 — Notifications service (P1)

**As the** system **I want** a single notification service **so that** all epics can notify users consistently.

**Acceptance criteria**
- Channels: in-app (MVP), email (MVP), web push (P1), Zalo OA/ZNS (P2, requires Zalo OA registration).
- Templates per event and language; per-user preferences; rate limiting; delivery logs.

### E8-S6 — External API cost controls (P0)

**As the** business **I want** to control spend on Google Maps and LLM APIs **so that** costs don't explode.

**Acceptance criteria**
- Central clients for Google Places/Routes and LLM with field-mask enforcement, caching, per-day budget caps, metrics (calls, cost estimate) and alerts.
- Per-user rate limit on itinerary generation (e.g. 10/day free).

### E8-S7 — Observability & reliability (P1)

**As an** engineer **I want** logs, metrics, traces and alerts **so that** we detect issues (e.g. failed Google sync jobs) quickly.

**Acceptance criteria**
- Structured logs with request id; metrics for API latency, sync job duration, generation success rate.
- Alerts: sync job failures, budget caps reached.
- Daily DB backups; restore tested.

### E8-S8 — Legal & compliance (P0)

**As the** business **I want** clear terms and privacy policy **so that** we comply with Vietnamese law (Decree 13/2023 on personal data protection) and partner ToS.

**Acceptance criteria**
- Terms of Service and Privacy Policy pages (vi/en); consent captured at signup.
- Clear statement that the app does not hold funds; money moves directly between users' bank accounts.
- Google Maps attribution and ToS compliance checklist reviewed before launch.
