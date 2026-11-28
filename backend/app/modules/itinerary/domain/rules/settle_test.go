package rules

import (
	"strings"
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
)

func TestPaymentsReduceWhatIsLeftToSettle(t *testing.T) {
	a, b, c := "a", "b", "c"
	notes := []entity.CostNote{note("dinner", 300_000, &a, SplitEqual(300_000, []string{a, b, c})...)}
	// B paid A back (not yet confirmed); C has not paid.
	payments := []entity.Payment{{From: b, To: a, AmountVnd: 100_000, Status: entity.PaymentSent}}
	bill := BuildBill([]string{a, b, c}, notes, payments)
	A, B := bill.Members[0], bill.Members[1]
	if A.BalanceVnd != 100_000 || B.BalanceVnd != 0 || B.SentVnd != 100_000 || A.ReceivedVnd != 100_000 {
		t.Fatalf("A %+v B %+v", A, B)
	}
	if len(bill.Transfers) != 1 || bill.Transfers[0] != (Transfer{From: c, To: a, AmountVnd: 100_000}) {
		t.Fatalf("transfers = %+v", bill.Transfers)
	}
	if Settled(bill, payments) {
		t.Fatal("settled while C still owes")
	}

	payments = append(payments, entity.Payment{From: c, To: a, AmountVnd: 100_000, Status: entity.PaymentConfirmed})
	bill = BuildBill([]string{a, b, c}, notes, payments)
	if len(bill.Transfers) != 0 || Settled(bill, payments) {
		t.Fatalf("B's payment is unconfirmed: transfers %+v", bill.Transfers)
	}
	payments[0].Status = entity.PaymentConfirmed
	if !Settled(bill, payments) {
		t.Fatal("everything is paid and confirmed")
	}
	if Settled(BuildBill([]string{a, b}, nil, nil), nil) {
		t.Fatal("a trip with no costs is not settled")
	}
}

func TestMoneyHandedToTheTreasurerBeforeTheTrip(t *testing.T) {
	// A and B each give the treasurer T 500k up front; T pays a 900k hotel for all three.
	tr, a, b := "t", "a", "b"
	notes := []entity.CostNote{note("hotel", 900_000, &tr, SplitEqual(900_000, []string{tr, a, b})...)}
	payments := []entity.Payment{
		{From: a, To: tr, AmountVnd: 500_000, Status: entity.PaymentConfirmed},
		{From: b, To: tr, AmountVnd: 500_000, Status: entity.PaymentConfirmed},
	}
	bill := BuildBill([]string{tr, a, b}, notes, payments)
	// T: +900k paid −300k share −1,000k received = −400k; A and B: −300k + 500k = +200k each.
	if bill.Members[0].BalanceVnd != -400_000 || bill.Members[1].BalanceVnd != 200_000 || len(bill.Transfers) != 2 {
		t.Fatalf("bill = %+v", bill)
	}
}

func TestCRC16(t *testing.T) {
	if got := CRC16("123456789"); got != "29B1" { // CRC-16/CCITT-FALSE check value
		t.Fatalf("CRC16 = %s", got)
	}
}

func TestVietQRRoundTrip(t *testing.T) {
	acc := BankAccount{BIN: "970436", Account: "0123456789"}
	payload := BuildVietQR(acc, 250_000, "DIDAU M03 Lan Nguyễn")
	if !strings.Contains(payload, "5406250000") || !strings.Contains(payload, "DIDAU M03 LAN NGUYEN") {
		t.Fatalf("payload = %s", payload)
	}
	got, err := ParseVietQR(payload)
	if err != nil || got.BIN != acc.BIN || got.Account != acc.Account {
		t.Fatalf("parse = %+v, %v", got, err)
	}

	// A static QR as banking apps show it: no amount, with the holder's name.
	static := BuildVietQR(acc, 0, "")
	if !strings.Contains(static, "010211") || strings.Contains(static, "5406") {
		t.Fatalf("static payload = %s", static)
	}
	named := strings.TrimSuffix(static, static[len(static)-8:]) + tag("59", "NGUYEN VAN LAN") + "6304"
	named += CRC16(named)
	if got, err := ParseVietQR(named); err != nil || got.Name != "NGUYEN VAN LAN" {
		t.Fatalf("named = %+v, %v", got, err)
	}
}

func TestParseVietQRRejects(t *testing.T) {
	good := BuildVietQR(BankAccount{BIN: "970422", Account: "99998888"}, 0, "")
	tampered := strings.Replace(good, "99998888", "99998889", 1)
	cases := map[string]error{
		"https://example.com":            ErrNotVietQR,
		"2|99|0901234567|NGUYEN VAN A|0": ErrNotVietQR, // an e-wallet's own format
		tampered:                         ErrQRChecksum,
		good[:20]:                        ErrNotVietQR,
	}
	for in, want := range cases {
		if _, err := ParseVietQR(in); err != want {
			t.Errorf("ParseVietQR(%q) = %v, want %v", in, err, want)
		}
	}
}

func TestTransferMemo(t *testing.T) {
	cases := map[string]string{
		"Đi Đâu M03 Lan":                      "DI DAU M03 LAN",
		"  hoàn   tiền!! ":                    "HOAN TIEN",
		"DIDAU M01 Nguyễn Thị Phương Thảo Vy": "DIDAU M01 NGUYEN THI", // whole words only, ≤ 25
	}
	for in, want := range cases {
		if got := TransferMemo(in); got != want {
			t.Errorf("TransferMemo(%q) = %q, want %q", in, got, want)
		}
	}
	if len(TransferMemo(strings.Repeat("a", 40))) != 25 {
		t.Error("a single long word is cut at 25")
	}
}

func TestBankLabel(t *testing.T) {
	if BankLabel("970436") != "Vietcombank" || BankLabel("123456") != "BIN 123456" {
		t.Fatal("labels")
	}
	seen := map[string]bool{}
	for _, b := range Banks {
		if len(b.BIN) != 6 || seen[b.BIN] {
			t.Fatalf("bad or duplicate BIN %q", b.BIN)
		}
		seen[b.BIN] = true
	}
}
