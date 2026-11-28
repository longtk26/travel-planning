# Epic 7 — Settle Up

> Status: IN PROGRESS · Priority: P0 · Depends on: Epic 5 (members, cost notes, bills)

## Goal

At the end of a trip, everyone **pays each other back in a few taps**: the app shows who pays whom, each transfer opens
a bank QR with the **amount and message already filled in**, and the receiver confirms. Nobody's money goes through
the app.

## Key decisions (2026-11-28)

- **No shared fund, no SePay.** Epic 6 was cut: friends pay as they go, note the costs (E5-S8) and settle at the end. A
  pooled fund would need the treasurer's SePay account (sign-up, possibly a paid plan), an OAuth app we never got
  confirmed, webhook handling and reading someone's real bank transactions, all for automatic payment confirmation.
  Among friends, "Lan marked it paid → An confirms" is enough.
- **The app never holds or moves money** (Decree 52/2024/ND-CP) and never connects to a bank. Members transfer with
  their own banking apps; the app only records what they say.
- **A member's bank QR is read in the browser and only its text is kept**: the bank (BIN) and account number from the
  VietQR. From that we draw **a new QR per transfer** with the amount and memo, so the payer's banking app opens
  filled in. A QR that is not a bank QR (e-wallet, unreadable photo) is kept **as an image** instead, re-encoded by the
  browser (≤ 800 px, metadata stripped). Members can also type their bank and account by hand.
- **Bank details are personal data** (Decree 13/2023): for **this trip only**, visible to the group's members only, and
  **deleted when the group is settled** or **30 days after the trip ends** (at least a week from when they were added,
  so an old trip can still be settled).

## Accounting model

For each member `i` (all amounts whole VND):

```
share_i   = Σ my part of every cost note                        ← "my trip cost" (E5-S9)
paid_i    = Σ cost notes I paid
sent_i    = Σ payments I made to other members
received_i= Σ payments other members made to me
balance_i = paid_i − (my part of notes with a payer) + sent_i − received_i     (> 0 receive, < 0 owe)
```

- Σ balance_i = 0. Notes without a recorded payer count in everyone's cost but not in balances.
- **Transfers left** = greedy largest debtor → largest creditor on the balances (deterministic). A payment counts as soon
  as it is marked sent, so the same transfer is never suggested twice while the receiver has not confirmed it.
- **Settled** = money was spent, no transfer is left and every payment is confirmed.
- Money handed to the treasurer before the trip is just a payment member → treasurer; the treasurer's paid notes then
  balance it out.

## Data model

- `trip_payouts`: member_id (PK), trip_id, kind (bank / image), bank_bin, account_number, account_name, image (≤ 1 MB),
  image_type, expires_at, updated_at.
- `trip_payments`: id, trip_id, from_member_id, to_member_id, amount_vnd, status (sent / confirmed), note,
  created_by_member_id, created_at, confirmed_at.

---

## Stories

### E7-S5 — Settle up (P0) ✅

**As a** group **I want** the fewest transfers that settle everyone **so that** we close the trip quickly.

**Acceptance criteria**
- The costs page has a **Thanh toán** (settle up) tab listing the transfers left (fewest, deterministic), mine first.
- Each transfer opens a QR drawn for exactly that amount with the memo `DIDAU <payer code> <payer name>` (ASCII, ≤ 25
  characters), plus the bank, account, amount and memo to copy. An image QR is shown as uploaded with the amount to type.
- The payer taps **Tôi đã chuyển** (sent, waits for the receiver); the receiver taps **Đã nhận được** (confirmed). The
  receiver can also record money they got in cash (confirmed at once).
- The owner/treasurer can record and confirm for members without an account.
- The receiver, owner or treasurer can remove a wrong payment; the payer can withdraw it until it is confirmed.
- When everything is settled the group sees "Đã thanh toán xong" and every bank detail of the trip is deleted.

### E7-S6 — Where I get paid back (P0) ✅

**As a** member **I want** to share my bank QR for this trip **so that** others can pay me back by scanning.

**Acceptance criteria**
- Upload a photo/screenshot of my bank QR; the browser reads it and only the bank + account are saved. If it is not a
  bank QR, the image itself is kept. Or pick a bank (NAPAS list) and type the account number and holder.
- Visible only to the group's members; shows when it will be deleted; I can change or remove it at any time.
- The owner/treasurer can add the QR of a member without an account.
- Deleted when the group is settled or 30 days after the trip (a worker job purges expired ones; reads never show them).

### E7-S10 — Record other payments (P0) ✅

**As a** member **I want** to record money I gave or received outside the suggested transfers **so that** balances stay
right (e.g. cash for the treasurer before the trip).

**Acceptance criteria**
- From, to, amount, optional note. Confirmed at once when recorded by the receiver; otherwise waits for them.
- Payments appear in the bills (sent / received) and the activity feed.

### E7-S2 — More split methods (P1)

**As a** member **I want** shares/weights and percentages **so that** costs are fair (e.g. a couple counts as 2 shares).

**Acceptance criteria**
- Shares/weights and percentage in addition to E5-S8's equal and exact splits; totals always match the amount.
- Accommodation can be split using room assignments (E4-S3).

### E7-S4 — Cost breakdown (P1)

**As a** member **I want** my trip cost by category **so that** I see where the money went.

**Acceptance criteria**
- Per member: share by category; group: total by category and per person vs. the E2-S8 estimate.

### E7-S7 — Edit history and disputes (P1)

**As a** member **I want** to see changes to notes and payments and flag mistakes **so that** the ledger is trustworthy.

**Acceptance criteria**
- Every create/edit/delete is in the activity feed (done for notes and payments in E5-S8 / E7-S5).
- Any member can flag a note with a comment; the owner/treasurer resolves.
- Optionally lock notes once settled (edits require the owner to unlock).

### E7-S8 — Trip report export (P1)

**As a** member **I want** to share the final report **so that** the group chat has it.

**Acceptance criteria**
- Copy as text (done in E5-S9); export an image/PDF summary and a CSV of notes and payments.

### E7-S9 — Receipt OCR (P2)

**As a** member **I want** to snap a receipt and have the amount filled in **so that** noting a cost is faster.

**Acceptance criteria**
- Upload/take photo → extract total, merchant, date → prefill the cost-note form; user confirms.

## Dropped with Epic 6

- E7-S1 "paid by Fund" expenses, E7-S3 drafts from fund out-transactions, payments auto-confirmed by webhook, the fund
  refund at close. The cost notes of Epic 5 (E5-S8) are the expenses.

## Implementation notes (built)

- Pure rules in `itinerary/domain/rules/`: `vietqr.go` (EMVCo TLV parse/build, CRC-16/CCITT-FALSE, memo), `banks.go`
  (NAPAS BIN list), `group.go` (`BuildBill` with payments, `Settled`); unit-tested in `settle_test.go`.
- Use cases in `itinerary/internal/use-cases/settle.go`; the costs view returns `settle` (transfers with their QR
  payload), `payments`, `payouts` (members only) and `settled`. QR images are served by
  `GET /trips/:id/payouts/:memberId/image` with `Cache-Control: private, no-store`.
- `cli purge-payouts` deletes expired bank details; `sync-places` (the worker) runs it on every pass.
- Frontend: `features/group/lib/read-qr.ts` (jsQR + canvas re-encode), `SettleView`, `PayDialog`, `PayoutCard`,
  `RecordPaymentDialog`.
