# Epic 7 — Expenses & Settlement

> Status: DRAFT · Priority: P0 · Depends on: Epic 5 (members), Epic 6 (fund transactions)

> Note (2026-11-28): Epic 5 now ships the basic ledger: cost notes per place with equal / exact splits, optional payer,
> member bills and suggested transfers (E5-S8, E5-S9). This epic extends it with the fund (Epic 6), drafts from bank
> transactions, more split methods, VietQR settlement, history and export.

## Goal

Record every trip expense — paid from the group fund **or** out of someone's own pocket — split it fairly, and show
**exactly how much each person's trip cost** and who owes whom at the end.

## Core accounting model

For each member `i`:

```
paid_i        = contributions to fund (Epic 6) + expenses paid personally
share_i       = Σ (member i's share of every expense)            ← "my trip cost"
fund_refund_i = member's share of remaining fund balance at close
balance_i     = paid_i − share_i                                  (>0: others owe them / refund, <0: they owe)
```

- Invariant: Σ balance_i = remaining fund balance (checked by tests).
- All amounts in VND as integers (no floats); rounding remainder of a split assigned deterministically (e.g. to payer) so totals always match.

## Data model (draft)

- `expense`: id, group_id, title, category (transport / accommodation / food / tickets / shopping / other), amount_vnd,
  paid_by (fund | member_id), paid_at, itinerary_item_id?, bank_transaction_id? (from Epic 6 out-transaction), receipt_image?,
  split_method (equal / exact / shares / percentage), created_by, status (draft / confirmed).
- `expense_split`: expense_id, member_id, amount_vnd.
- `settlement`: group_id, from_member_id, to_member_id (or fund), amount_vnd, status (suggested / paid / confirmed), memo_code.

---

## Stories

### E7-S1 — Add expense (P0)

**As a** member **I want** to log an expense quickly **so that** nothing is forgotten during the trip.

**Acceptance criteria**
- Fields: amount, title, category, paid by (Fund or a member), date/time, participants (default: all), optional receipt photo, optional link to itinerary item.
- Takes ≤ 3 taps for the common case "fund paid, split equally among everyone".
- Members can add expenses they paid themselves; only treasurer/owner can add "paid by Fund" expenses (or confirm drafts).

### E7-S2 — Split methods (P0)

**As a** member **I want** flexible split options **so that** costs are fair (e.g. not everyone drank beer).

**Acceptance criteria**
- Equal among selected participants; exact amounts; shares/weights (e.g. 2 shares for a couple); percentage.
- Validation: split totals must equal amount; rounding remainder handled per the model above.
- Accommodation can be split using room assignments (E4-S3).

### E7-S3 — Auto-draft expenses from fund out-transactions (P0)

**As a** treasurer **I want** payments made from the fund account to appear as draft expenses **so that** I only need to confirm them.

**Acceptance criteria**
- Each outgoing SePay transaction (E6-S5) creates a draft expense with amount, time, and bank content pre-filled, paid_by = Fund.
- Treasurer confirms (sets title/category/participants) or dismisses (not trip-related).
- Drafts are not counted in totals until confirmed.

### E7-S4 — Per-person cost summary (P0)

**As a** member **I want** to see exactly what my trip cost **so that** I know what I spent and what I owe or get back.

**Acceptance criteria**
- For each member: total share (my trip cost), breakdown by category, contributed to fund, paid personally, current balance (owe / receive).
- Group view: total trip cost, cost per person (actual), comparison with the estimate from E2-S8.
- Numbers update in real time as expenses/transactions are added.
- Every number is drill-down-able to the underlying expenses.

### E7-S5 — Settle up (P0)

**As a** group **I want** the minimum set of transfers to settle all balances **so that** we close the trip quickly.

**Acceptance criteria**
- Treasurer clicks "Close trip & settle"; remaining fund balance is distributed per the model (refunds come from the treasurer's account).
- Algorithm minimises the number of transfers (greedy max-creditor/max-debtor), with deterministic output; tests cover ≥ 10 scenarios incl. fund refund.
- Each suggested transfer shows a VietQR (receiver's bank account if they provided one; treasurer's fund account for payments to the fund) with memo code.
- Payments into the fund account are auto-confirmed via SePay webhook (Epic 6); others confirmed by the receiver.
- Trip moves to "Settled" when all transfers are confirmed.

### E7-S6 — Member payout accounts (P1)

**As a** member **I want** to save my bank account **so that** others can pay me back with a QR.

**Acceptance criteria**
- Member can add bank + account number + holder name in profile (visible only to members of groups they belong to, only at settlement).

### E7-S7 — Edit history and disputes (P1)

**As a** member **I want** to see changes to expenses and flag mistakes **so that** the ledger is trustworthy.

**Acceptance criteria**
- Every create/edit/delete is in an audit log visible to the group.
- Any member can flag an expense with a comment; treasurer resolves.
- Confirmed settlements lock the ledger (edits require owner unlock).

### E7-S8 — Trip report export (P1)

**As a** treasurer **I want** to export the final report **so that** I can share it in the group chat.

**Acceptance criteria**
- Export PDF / image summary (total, per person, top categories) and CSV of all expenses & transactions.
- Shareable read-only link.

### E7-S9 — Receipt OCR (P2)

**As a** member **I want** to snap a receipt and have the amount filled in **so that** logging is faster.

**Acceptance criteria**
- Upload/take photo → extract total amount, merchant, date → prefill E7-S1 form; user confirms.
