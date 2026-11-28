# Epic 5 — Group Trip

> Status: IN PROGRESS · Priority: P0 · Depends on: Epic 8 (auth: **Google sign-in only**), Epic 2 (trip)

## Goal

Turn a trip into a **group trip**: invite friends, assign roles (owner, treasurer, member), plan together, **note what the
group actually spends at each place**, and end the trip with **a bill for each member**. Settling up with bank QRs
(Epic 7) builds on these cost notes; the shared bank fund (Epic 6) was cut.

## Key decisions

- **Accounts are Google accounts only** (decided 2026-11-28). No email/password, no magic link; Zalo/phone stay out of
  scope. Anonymous trips (edit-token cookie) keep working and are attached to the account at sign-in.
- **The itinerary is a plan, not a record.** Plans change on the road without anyone updating the app, so costs are not
  read from the itinerary: members note what was really spent, at a place of the trip (or free text), as it happens.
- A cost note is split **equally** among all members or a chosen subset, or with **exact amounts per member**. Shares are
  stored in whole VND; the remainder of an equal split goes 1 ₫ at a time to the first participants by member code, so
  shares always add up to the amount.
- A note may record **who paid**. The bill shows each member's share of every note (their trip cost); when payers are
  recorded it also shows what they paid, their balance and the fewest transfers that settle the group.

## Roles

| Role | Can |
|------|-----|
| **Owner** | Everything: edit trip, manage members & roles, delete trip |
| **Treasurer** | Edit or delete any cost note and payment; record and confirm payments for members without an account (Epic 7) |
| **Member** | View trip, edit it when the owner allows "all members", note costs, edit/delete their own notes |
| **Guest** | A member added by email who has no account yet; shown with a placeholder avatar, appears in splits and bills, becomes a normal member the first time they sign in with Google using that email |

A trip has exactly one owner and at most one treasurer (owner can also be treasurer).

## Data model (draft)

- `group`: id, trip_id, name, invite_code, invite_expires_at, created_by.
- `group_member`: group_id, user_id?, email?, display_name, phone?, role, status (invited / joined / left), member_code (short code used in transfer memo, e.g. `M03`), joined_at.
  - Members without accounts ("guest members") are allowed so the organiser can track people who have not signed up yet.
- `cost_note`: id, trip_id, item/place reference? (place of the trip), title (traveller's text), category, amount_vnd,
  paid_by_member_id?, split_mode (equal / exact), spent_on, note, created_by_member_id.
- `cost_note_share`: note_id, member_id, amount_vnd (Σ = amount).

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

### E5-S3 — Add members by email (P0)

**As an** organiser **I want** to add a friend with just their email **so that** costs are split correctly for everyone,
even before they open the app.

**Acceptance criteria**
- The owner adds a member with **only an email** (decided 2026-11-28). Emails are compared case-insensitively and a
  person can be in a group once.
- If an account already uses that email, the member joins at once with the account's Google name and **avatar**.
- Otherwise the member gets the email's local part as a name and a **placeholder avatar** (status = joined,
  user_id = null). The first time someone signs in with Google using that email (or joins via the link), the slot is
  linked to their account: name and avatar update, their notes and bill stay.
- A guest can still claim a slot by joining via link and selecting their name (owner approves).

### E5-S4 — Manage roles and members (P0)

**As an** owner **I want** to assign a treasurer and manage members **so that** responsibilities are clear.

**Acceptance criteria**
- Owner can assign/unassign Treasurer, remove members, transfer ownership.
- Removing a member with non-zero balance (Epic 7) requires confirmation and keeps their ledger history.
- Every member has a unique short `member_code`, used in transfer memos (Epic 7).

### E5-S5 — Collaborative planning (P1)

**As a** group member **I want** to see changes and suggest edits **so that** we plan together.

**Acceptance criteria**
- All members see the itinerary update in near real time (websocket/SSE or polling ≤ 10 s).
- Members can comment on itinerary items.
- Configurable edit permission: "owner only" (default) or "all members".
- Activity feed: who changed what.

### E5-S8 — Note costs at places (P0)

**As a** group member **I want** to note what we spent at a place we went to **so that** the real costs are recorded even
when the plan changed on the road.

**Acceptance criteria**
- Any joined member can add a note: place of the trip (from the itinerary, or free text), amount, category, date,
  optional "paid by" (a member), optional note.
- Split **equally** among all members (default) or selected members, or **separately** with an exact amount per member;
  exact amounts must add up to the total; equal splits are whole VND with a deterministic remainder.
- The creator, the owner and the treasurer can edit or delete a note; every change appears in the activity feed.
- Notes are grouped by day and place; a place note shows the place's current name (Google names are not stored).

### E5-S9 — Member bill (P0)

**As a** member **I want** a bill of the trip **so that** I know exactly what my trip cost and what I owe or get back.

**Acceptance criteria**
- For each member: every note they share in with their part, their total (my trip cost), what they paid, and their
  balance (+ receive / − owe) from the notes that record a payer.
- Group view: total spent, cost per member, comparison with the estimate (E2-S8), and the fewest transfers to settle
  (greedy largest debtor → largest creditor, deterministic).
- Members who left keep their lines; guests have bills too.
- Copy the bill as text for Zalo/Messenger.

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

---

## Implementation notes (built)

- **Accounts** (`backend/app/modules/account`, replaces the template's `auth`/`users`): Google OpenID Connect with
  PKCE, state and nonce; sessions in an httpOnly cookie, hashed in `user_sessions`, rotated daily with a short grace
  window. The engine puts the signed-in user on every request (`middlewares.Session`). Anonymous trips are attached to
  the account at sign-in; an owned trip no longer opens with its token alone.
- **Groups live in the itinerary module** (a group is 1:1 with a trip, and trip access depends on membership — two Fx
  modules would form a cycle, as for destinations/places in Epic 1). Every trip operation takes a `Caller` (edit token +
  account) and `tripAccess` decides view / edit / manage.
- Tables: `trip_groups`, `trip_members` (guests have no user; unique owner, treasurer and joined user per trip),
  `trip_activities`, `cost_notes`, `cost_note_shares`. Pure rules in `itinerary/domain/rules/group.go` (member codes,
  splits, bills, settlement) are unit-tested; a use-case scenario test covers create → join → claim → notes → bills →
  removal → ownership transfer.
- Frontend: sign-in in the header, `/tham-gia/<code>` (`/en/join/<code>`), the trip workspace gains **Nhóm** and
  **Chi phí** tabs (`/chuyen-di/<id>/nhom`, `/chuyen-di/<id>/chi-phi`), view-only itinerary for members without edit
  rights, group pages and the trip page refresh every 10 s (E5-S5 polling).

## Not built yet

- E5-S2 owner notification on join: the activity feed records it; notifications come with E5-S7 / E8-S5.
- E5-S5 comments on itinerary items; activity for itinerary edits (versions do not record who saved them yet).
- E5-S6 polls (P2), E5-S7 notifications (P1).
- Epic 7's extra split methods, cost breakdown, export and receipts (settling up with VietQR is built in Epic 7).
