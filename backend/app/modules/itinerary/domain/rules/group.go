package rules

import (
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
)

// Group trips (Epic 5): member codes, cost splits, member bills and settlement. Amounts are whole VND (int64).

const MaxGroupMembers = 30

// NextMemberCode returns the next free code: M01, M02, … (M100 beyond 99).
func NextMemberCode(existing []string) string {
	n := 0
	for _, c := range existing {
		if len(c) > 1 && c[0] == 'M' {
			if v, err := strconv.Atoi(c[1:]); err == nil && v > n {
				n = v
			}
		}
	}
	return fmt.Sprintf("M%02d", n+1)
}

// SplitEqual divides amount among the participants (given in member-code order): everyone gets the floor and the
// remainder goes 1 ₫ at a time to the first participants, so shares always add up to the amount.
func SplitEqual(amount int64, participants []string) []entity.CostShare {
	if len(participants) == 0 {
		return nil
	}
	n := int64(len(participants))
	base, rest := amount/n, amount%n
	out := make([]entity.CostShare, len(participants))
	for i, id := range participants {
		out[i] = entity.CostShare{MemberID: id, AmountVnd: base}
		if int64(i) < rest {
			out[i].AmountVnd++
		}
	}
	return out
}

var (
	ErrSplitSum       = errors.New("the amounts per member must add up to the total")
	ErrSplitEmpty     = errors.New("choose at least one member")
	ErrSplitNegative  = errors.New("amounts cannot be negative")
	ErrSplitDuplicate = errors.New("a member appears twice")
)

// ValidateExact checks an exact split: no duplicates, no negatives, at least one positive share, sum = amount.
func ValidateExact(amount int64, shares []entity.CostShare) error {
	seen := map[string]bool{}
	var sum int64
	positive := false
	for _, s := range shares {
		if seen[s.MemberID] {
			return ErrSplitDuplicate
		}
		seen[s.MemberID] = true
		if s.AmountVnd < 0 {
			return ErrSplitNegative
		}
		positive = positive || s.AmountVnd > 0
		sum += s.AmountVnd
	}
	if !positive {
		return ErrSplitEmpty
	}
	if sum != amount {
		return ErrSplitSum
	}
	return nil
}

// BillLine is a member's part of one note.
type BillLine struct {
	NoteID    string `json:"note_id"`
	AmountVnd int64  `json:"amount_vnd"`
}

// MemberBill is what one member's trip cost (E5-S9). Paid and Balance count only notes that record a payer.
type MemberBill struct {
	MemberID    string     `json:"member_id"`
	Lines       []BillLine `json:"lines"`
	ShareVnd    int64      `json:"share_vnd"`    // my trip cost: my part of every note
	PaidVnd     int64      `json:"paid_vnd"`     // what I paid for the group
	SentVnd     int64      `json:"sent_vnd"`     // what I transferred to other members (E7-S5)
	ReceivedVnd int64      `json:"received_vnd"` // what other members transferred to me
	BalanceVnd  int64      `json:"balance_vnd"`  // still to settle: > 0 receive, < 0 owe
}

type Transfer struct {
	From      string `json:"from_member_id"`
	To        string `json:"to_member_id"`
	AmountVnd int64  `json:"amount_vnd"`
}

type Bill struct {
	TotalVnd     int64        `json:"total_vnd"`
	UntrackedVnd int64        `json:"untracked_vnd"` // notes without a payer: in everyone's cost, not in balances
	Members      []MemberBill `json:"members"`
	Transfers    []Transfer   `json:"transfers"` // what is left to settle, after the payments already made
}

// BuildBill totals the notes per member and subtracts the payments members made to each other; members are listed
// in the given order (member-code order). Sent payments count too, so a transfer is not suggested twice while the
// receiver has not confirmed it yet.
func BuildBill(memberIDs []string, notes []entity.CostNote, payments []entity.Payment) Bill {
	idx := map[string]int{}
	bill := Bill{Members: make([]MemberBill, len(memberIDs)), Transfers: []Transfer{}}
	for i, id := range memberIDs {
		idx[id] = i
		bill.Members[i] = MemberBill{MemberID: id, Lines: []BillLine{}}
	}
	for _, n := range notes {
		bill.TotalVnd += n.AmountVnd
		if n.PaidBy == nil {
			bill.UntrackedVnd += n.AmountVnd
		} else if i, ok := idx[*n.PaidBy]; ok {
			bill.Members[i].PaidVnd += n.AmountVnd
			bill.Members[i].BalanceVnd += n.AmountVnd
		}
		for _, s := range n.Shares {
			i, ok := idx[s.MemberID]
			if !ok || s.AmountVnd == 0 {
				continue
			}
			m := &bill.Members[i]
			m.Lines = append(m.Lines, BillLine{NoteID: n.ID, AmountVnd: s.AmountVnd})
			m.ShareVnd += s.AmountVnd
			if n.PaidBy != nil {
				m.BalanceVnd -= s.AmountVnd
			}
		}
	}
	for _, p := range payments {
		from, okFrom := idx[p.From]
		to, okTo := idx[p.To]
		if !okFrom || !okTo {
			continue
		}
		bill.Members[from].SentVnd += p.AmountVnd
		bill.Members[from].BalanceVnd += p.AmountVnd
		bill.Members[to].ReceivedVnd += p.AmountVnd
		bill.Members[to].BalanceVnd -= p.AmountVnd
	}
	balances := make([]int64, len(bill.Members))
	for i := range bill.Members {
		balances[i] = bill.Members[i].BalanceVnd
	}
	bill.Transfers = Settle(memberIDs, balances)
	return bill
}

// Settled reports whether nothing is left to pay: money was spent, every balance is zero and every payment is
// confirmed.
func Settled(bill Bill, payments []entity.Payment) bool {
	if bill.TotalVnd == 0 || len(bill.Transfers) > 0 {
		return false
	}
	for _, p := range payments {
		if p.Status != entity.PaymentConfirmed {
			return false
		}
	}
	return true
}

// Settle returns the transfers that bring every balance to zero, few in number: repeatedly the largest debtor pays
// the largest creditor (ties broken by list order, so the result is deterministic). Balances must add up to zero.
func Settle(ids []string, balances []int64) []Transfer {
	type party struct {
		i   int
		amt int64
	}
	var debtors, creditors []party
	for i, b := range balances {
		switch {
		case b < 0:
			debtors = append(debtors, party{i, -b})
		case b > 0:
			creditors = append(creditors, party{i, b})
		}
	}
	order := func(a, b party) int {
		if a.amt != b.amt {
			if a.amt > b.amt {
				return -1
			}
			return 1
		}
		return a.i - b.i
	}
	out := []Transfer{}
	for len(debtors) > 0 && len(creditors) > 0 {
		slices.SortStableFunc(debtors, order)
		slices.SortStableFunc(creditors, order)
		d, c := &debtors[0], &creditors[0]
		amt := min(d.amt, c.amt)
		out = append(out, Transfer{From: ids[d.i], To: ids[c.i], AmountVnd: amt})
		d.amt -= amt
		c.amt -= amt
		if d.amt == 0 {
			debtors = debtors[1:]
		}
		if c.amt == 0 {
			creditors = creditors[1:]
		}
	}
	return out
}
