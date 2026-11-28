# Epic 6 — Group Fund (SePay)

> Status: **CUT** (2026-11-28) · Was: P0 · Replaced by Epic 7 (settle up with members' own bank QRs)

## Why it was cut

Groups of friends pay as they go and settle at the end, which Epic 5 (cost notes, bills) and Epic 7 (settle up) cover
without a shared account. A SePay-backed fund only adds automatic payment confirmation, and costs a lot for it:

- The treasurer needs their own SePay account, possibly on a paid plan: friction at the worst moment (before the trip).
- SePay's OAuth2 app registration, money-out reporting and webhook guarantees were never confirmed.
- Webhook ingestion, encrypted tokens, an unmatched-transactions queue and reading someone's real bank transactions add
  build cost and a privacy burden.

Instead, each member shares their bank QR for the trip only (read in the browser; only bank + account kept), each
transfer gets a QR with the amount and memo filled in, and receivers confirm by hand (Epic 7, E7-S5/S6). Money handed
to a treasurer before the trip is recorded as an ordinary payment (E7-S10). The draft below is kept for reference.

---

## Goal

Give each group **one main bank account** (the "quỹ chung") that everyone transfers into, and let the app **automatically
detect and match every transfer** to the right member using SePay — no screenshots, no manual tallying.

## Key decision — we never hold money

Under **Decree 52/2024/ND-CP**, holding or moving customers' funds (e-wallet, collection services) requires an SBV
intermediary payment licence. Therefore:

- The fund is the **treasurer's own bank account**, linked to **the treasurer's own SePay account**.
- Our app connects via **SePay OAuth2** (Authorization Code flow) with read scopes (`bank-account:read`, `transaction:read`)
  and `webhook:write` to register a webhook for that bank account.
- The app only **reads** transactions and maintains a ledger. Payments are ordinary bank transfers member → treasurer via VietQR.
- Fallback (if a treasurer doesn't want to connect SePay): **manual mode** — contributions marked by the treasurer.

> ⚠️ To confirm with SePay before build: OAuth2 app registration process, pricing/plan required for the treasurer,
> whether money-out transactions are delivered for the treasurer's bank, and webhook delivery guarantees (retries, signing).

## Payment matching design

- Each contribution request has a memo code: `TP{tripCode} {memberCode}` e.g. `TP8K2 M03` — short, no diacritics
  (VietQR descriptions should be ≤ ~19 chars, ASCII).
- QR: `https://qr.sepay.vn/img?acc={acc}&bank={bank}&amount={amount}&des={memo}`.
- Webhook → find code in transfer content → match trip + member → record contribution. Unmatched → "unassigned" queue.
- Idempotency key = SePay transaction id.

## Data model (draft)

- `fund_account`: group_id, treasurer_member_id, mode (sepay / manual), bank_short_name, account_number (masked in UI), account_holder,
  sepay_bank_account_id, oauth tokens (encrypted), webhook_id, status (pending / active / disconnected).
- `contribution_request`: group_id, member_id, amount_vnd, memo_code, due_date, status (pending / partially_paid / paid / waived).
- `bank_transaction`: id, fund_account_id, sepay_tx_id (unique), direction (in/out), amount_vnd, content, reference_code,
  transaction_at, raw_payload (json), match_status (matched / unmatched / ignored), matched_member_id?, matched_expense_id?.

---

## Stories

### E6-S1 — Treasurer connects bank account via SePay (P0)

**As a** treasurer **I want** to connect my bank account through SePay **so that** group transfers are tracked automatically.

**Acceptance criteria**
- "Connect SePay" starts OAuth2 authorization; on callback we exchange the code (valid 5 min, single use) for tokens and store them encrypted.
- Treasurer selects which linked bank account is the group fund (from `bank-account:read` list).
- App registers a webhook for that account (`webhook:write`) pointing to our endpoint; stores `webhook_id`.
- Status page shows bank, masked account number, holder name, connection status, last transaction received.
- Disconnect: deletes webhook, revokes/deletes tokens; history is kept.
- Guide shown for treasurers without a SePay account (signup + link bank), with link to SePay.

### E6-S2 — Manual fund mode (P0)

**As a** treasurer **without** SePay **I want** to still use the group fund **so that** the group can use the app anyway.

**Acceptance criteria**
- Treasurer enters bank name, account number, holder name → QR generated the same way.
- Treasurer marks contributions as received manually (amount, date, optional note/screenshot).
- Can switch to SePay mode later without losing data.

### E6-S3 — Request contributions (P0)

**As a** treasurer **I want** to ask each member to contribute an amount **so that** we collect money before/during the trip.

**Acceptance criteria**
- Create a request round: same amount for all (default = per-person estimate from E2-S8), or custom per member; due date.
- Each member gets a contribution request with a unique memo code and is notified.
- Multiple rounds allowed (e.g. deposit before trip, top-up during trip).

### E6-S4 — Pay with VietQR (P0)

**As a** member **I want** to scan a QR to pay my share **so that** I don't type account number, amount or memo.

**Acceptance criteria**
- Member sees their pending request: QR image (SePay QR URL with acc, bank, amount, des), plus copyable account number, amount, memo.
- On mobile, a "Open banking app" helper (VietQR deep link where supported) and "Save QR image".
- Shows warning: "Keep the memo exactly as shown so we can match your payment".
- Status updates to Paid in real time once the webhook arrives (no page refresh needed).

### E6-S5 — Webhook ingestion and auto-matching (P0)

**As the** system **I want** to receive SePay webhooks and match transactions **so that** contributions are recorded automatically.

**Acceptance criteria**
- Webhook endpoint authenticates SePay (API key / signature as configured by SePay), responds 2xx quickly, processes asynchronously.
- Idempotent on SePay transaction id; duplicate deliveries do not double-count.
- Incoming (`in`) transaction with a valid memo code → matched to member + request; partial / over-payment handled (status partially_paid; excess kept as member credit).
- Incoming without valid code → `unmatched` queue for treasurer.
- Outgoing (`out`) transaction → creates a **draft expense** for Epic 7 (treasurer confirms category and split).
- Transactions for accounts not linked to an active fund are ignored and logged.
- Reconciliation job: periodically fetches transactions via API (`transaction:read`) for the trip period to catch missed webhooks.
- Tested end-to-end with SePay **test mode** simulated transactions.

### E6-S6 — Resolve unmatched transactions (P0)

**As a** treasurer **I want** to assign unmatched transfers to a member **so that** nobody's payment is lost.

**Acceptance criteria**
- List of unmatched incoming transactions (amount, time, content); treasurer assigns to member/request or marks "not related to trip".
- Suggested match shown when amount equals a pending request or the content contains a member's name.

### E6-S7 — Fund dashboard (P0)

**As a** group member **I want** to see the fund status **so that** everything is transparent.

**Acceptance criteria**
- Shows: total collected, total spent from fund, current fund balance (ledger-based), per-member contributed vs requested, outstanding amounts.
- Full transaction list (in/out) visible to all members, with match info.
- Members can see but not change data; treasurer/owner can edit with audit trail.

### E6-S8 — Payment reminders (P1)

**As a** treasurer **I want** automatic reminders for unpaid members **so that** I don't have to chase people.

**Acceptance criteria**
- Reminders X days before due date and on due date to members with pending requests (in-app + email; Zalo later).
- Treasurer can send a manual "nudge".

### E6-S9 — Security & privacy (P0)

**As a** treasurer **I want** my bank data protected **so that** I can trust the app.

**Acceptance criteria**
- OAuth tokens encrypted at rest (KMS / envelope encryption); never sent to the frontend.
- Account number masked for non-treasurers except where needed to pay (QR screen).
- Only transactions within the trip's fund window (configurable start/end) are shown to group members; treasurer can exclude any transaction (e.g. personal salary) from the group view.
- All fund actions recorded in an audit log.
