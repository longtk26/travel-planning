package rules

import (
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
)

func TestNextMemberCode(t *testing.T) {
	if got := NextMemberCode(nil); got != "M01" {
		t.Errorf("first = %s", got)
	}
	if got := NextMemberCode([]string{"M01", "M07", "M03"}); got != "M08" {
		t.Errorf("after M07 = %s", got)
	}
	if got := NextMemberCode([]string{"M99"}); got != "M100" {
		t.Errorf("after M99 = %s", got)
	}
}

func TestSplitEqualKeepsTheTotal(t *testing.T) {
	shares := SplitEqual(100_000, []string{"a", "b", "c"})
	if shares[0].AmountVnd != 33_334 || shares[1].AmountVnd != 33_333 || shares[2].AmountVnd != 33_333 {
		t.Fatalf("shares = %+v", shares)
	}
	shares = SplitEqual(5, []string{"a", "b", "c"})
	if shares[0].AmountVnd+shares[1].AmountVnd+shares[2].AmountVnd != 5 || shares[0].AmountVnd != 2 {
		t.Fatalf("tiny remainder = %+v", shares)
	}
}

func TestValidateExact(t *testing.T) {
	ok := []entity.CostShare{{MemberID: "a", AmountVnd: 70_000}, {MemberID: "b", AmountVnd: 30_000}}
	if err := ValidateExact(100_000, ok); err != nil {
		t.Fatal(err)
	}
	cases := map[error][]entity.CostShare{
		ErrSplitSum:       {{MemberID: "a", AmountVnd: 70_000}},
		ErrSplitDuplicate: {{MemberID: "a", AmountVnd: 50_000}, {MemberID: "a", AmountVnd: 50_000}},
		ErrSplitNegative:  {{MemberID: "a", AmountVnd: 120_000}, {MemberID: "b", AmountVnd: -20_000}},
		ErrSplitEmpty:     {{MemberID: "a", AmountVnd: 0}},
	}
	for want, shares := range cases {
		if err := ValidateExact(100_000, shares); err != want {
			t.Errorf("want %v, got %v", want, err)
		}
	}
}

func note(id string, amount int64, paidBy *string, shares ...entity.CostShare) entity.CostNote {
	return entity.CostNote{ID: id, AmountVnd: amount, PaidBy: paidBy, Shares: shares}
}

func TestBuildBillBalancesAndSettles(t *testing.T) {
	a, b, c := "a", "b", "c"
	notes := []entity.CostNote{
		// Dinner 300k paid by A, split equally.
		note("dinner", 300_000, &a, SplitEqual(300_000, []string{a, b, c})...),
		// Coffee: exact amounts, paid by B.
		note("coffee", 90_000, &b, entity.CostShare{MemberID: a, AmountVnd: 30_000}, entity.CostShare{MemberID: b, AmountVnd: 60_000}),
		// Market: nobody recorded who paid.
		note("market", 60_000, nil, SplitEqual(60_000, []string{b, c})...),
	}
	bill := BuildBill([]string{a, b, c}, notes, nil)
	if bill.TotalVnd != 450_000 || bill.UntrackedVnd != 60_000 {
		t.Fatalf("totals = %+v", bill)
	}
	A, B, C := bill.Members[0], bill.Members[1], bill.Members[2]
	if A.ShareVnd != 130_000 || B.ShareVnd != 190_000 || C.ShareVnd != 130_000 {
		t.Fatalf("shares A %d B %d C %d", A.ShareVnd, B.ShareVnd, C.ShareVnd)
	}
	// Balances count only paid notes: A paid 300k, owes 130k → +170k; B paid 90k, owes 160k → −70k; C owes 100k.
	if A.BalanceVnd != 170_000 || B.BalanceVnd != -70_000 || C.BalanceVnd != -100_000 {
		t.Fatalf("balances A %d B %d C %d", A.BalanceVnd, B.BalanceVnd, C.BalanceVnd)
	}
	if len(bill.Transfers) != 2 || bill.Transfers[0] != (Transfer{From: c, To: a, AmountVnd: 100_000}) ||
		bill.Transfers[1] != (Transfer{From: b, To: a, AmountVnd: 70_000}) {
		t.Fatalf("transfers = %+v", bill.Transfers)
	}
	if len(C.Lines) != 2 {
		t.Fatalf("C's lines = %+v", C.Lines)
	}
}

func TestSettleScenarios(t *testing.T) {
	cases := []struct {
		balances []int64
		want     int // number of transfers
	}{
		{[]int64{0, 0, 0}, 0},
		{[]int64{100, -100}, 1},
		{[]int64{300, -100, -100, -100}, 3},
		{[]int64{100, 100, -200}, 2},
		{[]int64{50, -20, -30, 40, -40}, 4},
	}
	for _, c := range cases {
		ids := make([]string, len(c.balances))
		for i := range ids {
			ids[i] = string(rune('a' + i))
		}
		out := Settle(ids, c.balances)
		if len(out) != c.want {
			t.Errorf("%v: %d transfers %+v", c.balances, len(out), out)
		}
		net := map[string]int64{}
		for _, tr := range out {
			if tr.AmountVnd <= 0 {
				t.Errorf("non-positive transfer %+v", tr)
			}
			net[tr.From] -= tr.AmountVnd
			net[tr.To] += tr.AmountVnd
		}
		for i, b := range c.balances {
			if net[ids[i]] != b {
				t.Errorf("%v: %s ends at %d, want %d", c.balances, ids[i], net[ids[i]], b)
			}
		}
	}
	// Deterministic: same input, same output.
	a := Settle([]string{"a", "b", "c"}, []int64{100, -50, -50})
	b := Settle([]string{"a", "b", "c"}, []int64{100, -50, -50})
	if len(a) != 2 || a[0] != b[0] || a[0].From != "b" {
		t.Errorf("deterministic order: %+v", a)
	}
}
