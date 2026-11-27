# Epic 5 — Group Trip

> Status: DRAFT · Priority: P0 · Depends on: Epic 8 (auth), Epic 2 (trip)

## Goal

Turn a trip into a **group trip**: invite friends, assign roles (owner, treasurer, member), plan together, and prepare the
group for the shared fund (Epic 6) and expense tracking (Epic 7).

## Roles

| Role | Can |
|------|-----|
| **Owner** | Everything: edit trip, manage members & roles, delete trip |
| **Treasurer** | Connect the group bank account (Epic 6), confirm contributions, manage expenses |
| **Member** | View trip, propose edits / vote, contribute, log own expenses |

A trip has exactly one owner and at most one treasurer (owner can also be treasurer).

## Data model (draft)

- `group`: id, trip_id, name, invite_code, invite_expires_at, created_by.
- `group_member`: group_id, user_id?, display_name, phone?, role, status (invited / joined / left), member_code (short code used in transfer memo, e.g. `M03`), joined_at.
  - Members without accounts ("guest members") are allowed so the organiser can track people who never sign up.

---

## Stories

### E5-S1 — Create group from a trip (P0)

**As a** trip owner **I want** to convert my trip into a group trip **so that** friends can join.

**Acceptance criteria**
- Owner can name the group; owner becomes a member with role Owner.
- A unique invite link + QR code is generated (expiry configurable, default 14 days, can be regenerated/revoked).

### E5-S2 — Join via invite link (P0)

**As a** friend **I want** to join from a link shared on Zalo/Messenger **so that** I can see the plan.

**Acceptance criteria**
- Opening the link shows trip preview; user logs in/signs up (Epic 8) and joins with role Member.
- Invalid/expired/revoked link shows a clear error.
- Max group size configurable (default 30).
- Owner gets a notification when someone joins.

### E5-S3 — Add guest members (P0)

**As an** organiser **I want** to add members who don't use the app **so that** costs are still split correctly for everyone.

**Acceptance criteria**
- Add member by name (and optional phone); status = joined, user_id = null.
- A guest can later claim their slot by joining via link and selecting their name (owner approves).

### E5-S4 — Manage roles and members (P0)

**As an** owner **I want** to assign a treasurer and manage members **so that** responsibilities are clear.

**Acceptance criteria**
- Owner can assign/unassign Treasurer, remove members, transfer ownership.
- Removing a member with non-zero balance (Epic 7) requires confirmation and keeps their ledger history.
- Every member has a unique short `member_code` used for payment matching (Epic 6).

### E5-S5 — Collaborative planning (P1)

**As a** group member **I want** to see changes and suggest edits **so that** we plan together.

**Acceptance criteria**
- All members see the itinerary update in near real time (websocket/SSE or polling ≤ 10 s).
- Members can comment on itinerary items.
- Configurable edit permission: "owner only" (default) or "all members".
- Activity feed: who changed what.

### E5-S6 — Polls / voting (P2)

**As a** group **I want** to vote between options (e.g. two hotels, two cafés) **so that** we decide quickly.

**Acceptance criteria**
- Owner creates a poll from 2–5 options (places, accommodations, transport, dates); members vote; deadline; result can be applied to the itinerary in one tap.

### E5-S7 — Group notifications (P1)

**As a** member **I want** to be notified about important group events **so that** I don't miss anything.

**Acceptance criteria**
- Events: joined, itinerary changed, contribution request, payment received, expense added, settlement ready.
- Channels: in-app + email (MVP); Zalo OA / web push later (Epic 8).
- Per-user notification preferences.
