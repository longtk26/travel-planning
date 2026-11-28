package usecases

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/vntime"
)

// Epic 7: bank details for this trip only, transfers with a filled-in QR, confirmations, and forgetting the bank
// details once the group is settled.
func TestSettleUpFromQRToSettled(t *testing.T) {
	env := newEnv(nil)
	ctx := context.Background()
	id, token := createTrip(t, env)
	an := Caller{Token: token, UserID: "user-an", Name: "An"}
	binh, stranger := user("user-binh", "Bình"), user("user-x", "X")
	g, err := env.uc.CreateGroup(ctx, id, an, dto.CreateGroupDto{Name: "G"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.uc.JoinInvite(ctx, g.Invite.Code, binh, dto.JoinDto{}); err != nil {
		t.Fatal(err)
	}
	if g, err = env.uc.AddMember(ctx, id, an, dto.AddMemberDto{Email: "lan@example.com"}); err != nil {
		t.Fatal(err)
	}
	anID, binhID, lanID := memberByName(t, g, "An").ID, memberByName(t, g, "Bình").ID, memberByName(t, g, "lan").ID

	// Dinner 300k paid by An for the three of them: Bình and Lan each owe An 100k.
	costs, err := env.uc.CreateCost(ctx, id, an, dto.CostNoteDto{Title: "Lẩu", Category: "food", AmountVnd: 300_000,
		PaidBy: &anID, SplitMode: "equal", SpentOn: "2026-12-05"})
	if err != nil {
		t.Fatal(err)
	}
	if len(costs.Settle) != 2 || costs.Settle[0].QR != "" || costs.Settled {
		t.Fatalf("no bank details yet: %+v", costs.Settle)
	}

	// An shares his bank QR (the text the browser read from the image); only the bank and account are kept.
	static := rules.BuildVietQR(rules.BankAccount{BIN: "970436", Account: "0123456789"}, 0, "")
	if _, err := env.uc.SetPayout(ctx, id, anID, binh, dto.PayoutDto{QR: static}); status(err) != http.StatusForbidden {
		t.Fatalf("only An sets An's bank details: %v", err)
	}
	costs, err = env.uc.SetPayout(ctx, id, anID, an, dto.PayoutDto{QR: static, AccountName: "Nguyen Van An"})
	if err != nil {
		t.Fatal(err)
	}
	if len(costs.Payouts) != 1 || costs.Payouts[0].BankName != "Vietcombank" || costs.Payouts[0].AccountName != "NGUYEN VAN AN" {
		t.Fatalf("payouts = %+v", costs.Payouts)
	}
	// The trip is 5–6/12: kept until 30 days after it ends.
	if want := time.Date(2027, 1, 6, 0, 0, 0, 0, vntime.Location); !costs.Payouts[0].ExpiresAt.Equal(want) {
		t.Fatalf("kept until 30 days after the trip: %v", costs.Payouts[0].ExpiresAt)
	}
	// Every transfer to An carries a QR for exactly that amount, with the payer in the memo.
	for _, tr := range costs.Settle {
		acc, err := rules.ParseVietQR(tr.QR)
		if err != nil || acc.Account != "0123456789" || !strings.Contains(tr.QR, "5406100000") || !strings.HasPrefix(tr.Memo, "DIDAU M0") {
			t.Fatalf("transfer = %+v (%v)", tr, err)
		}
	}

	// An e-wallet QR is not a bank QR: 422, and the browser keeps the image instead.
	if _, err := env.uc.SetPayout(ctx, id, binhID, binh, dto.PayoutDto{QR: "2|99|0901234567|BINH|0"}); status(err) != http.StatusUnprocessableEntity {
		t.Fatalf("not a bank QR: %v", err)
	}
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)
	if _, err := env.uc.SetPayoutImage(ctx, id, binhID, binh, []byte("<svg/>"), "vi"); status(err) != http.StatusBadRequest {
		t.Fatalf("only images: %v", err)
	}
	if _, err := env.uc.SetPayoutImage(ctx, id, binhID, binh, png, "vi"); err != nil {
		t.Fatal(err)
	}
	if img, kind, err := env.uc.PayoutImage(ctx, id, binhID, an); err != nil || kind != "image/png" || len(img) != len(png) {
		t.Fatalf("members see the image: %s %v", kind, err)
	}
	if _, _, err := env.uc.PayoutImage(ctx, id, binhID, stranger); err == nil {
		t.Fatal("people outside the group never see bank details")
	}
	// The owner can set the bank details of a member without an account.
	if _, err := env.uc.SetPayout(ctx, id, lanID, an, dto.PayoutDto{BankBIN: "970422", AccountNumber: "9999 8888"}); err != nil {
		t.Fatal(err)
	}

	// Bình pays An: it counts at once (no second suggestion) and waits for An's confirmation.
	costs, err = env.uc.RecordPayment(ctx, id, binh, dto.PaymentDto{From: binhID, To: anID, AmountVnd: 100_000})
	if err != nil {
		t.Fatal(err)
	}
	if len(costs.Payments) != 1 || costs.Payments[0].Status != "sent" || costs.Payments[0].CanConfirm || len(costs.Settle) != 1 {
		t.Fatalf("payments = %+v settle = %+v", costs.Payments, costs.Settle)
	}
	payID := costs.Payments[0].ID
	if _, err := env.uc.ConfirmPayment(ctx, id, payID, binh, "vi"); status(err) != http.StatusForbidden {
		t.Fatalf("only the receiver confirms: %v", err)
	}
	if _, err := env.uc.RecordPayment(ctx, id, binh, dto.PaymentDto{From: lanID, To: anID, AmountVnd: 1}); status(err) != http.StatusForbidden {
		t.Fatalf("a member cannot record other people's payments: %v", err)
	}
	if _, err := env.uc.ConfirmPayment(ctx, id, payID, an, "vi"); err != nil {
		t.Fatal(err)
	}

	// Lan hands An cash; An records it as the receiver, so it is confirmed at once and the group is settled.
	costs, err = env.uc.RecordPayment(ctx, id, an, dto.PaymentDto{From: lanID, To: anID, AmountVnd: 100_000, Note: "tiền mặt"})
	if err != nil {
		t.Fatal(err)
	}
	if !costs.Settled || len(costs.Settle) != 0 || len(costs.Payouts) != 0 || len(env.groups.payouts) != 0 {
		t.Fatalf("settled and bank details forgotten: settled=%v payouts=%d", costs.Settled, len(env.groups.payouts))
	}
	if _, err := env.uc.DeletePayment(ctx, id, payID, binh, "vi"); status(err) != http.StatusForbidden {
		t.Fatalf("the payer cannot remove a confirmed payment: %v", err)
	}
	if costs, err = env.uc.DeletePayment(ctx, id, payID, an, "vi"); err != nil || costs.Settled || len(costs.Settle) != 1 {
		t.Fatalf("the receiver removes it: %v %+v", err, costs.Settle)
	}
	if _, err := env.uc.RemoveMember(ctx, id, binhID, an, dto.RemoveMemberQueryDto{}); status(err) != http.StatusConflict {
		t.Fatalf("a member with payments needs confirmation to be removed: %v", err)
	}
}

func TestExpiredPayoutsAreHiddenAndPurged(t *testing.T) {
	env := newEnv(nil)
	ctx := context.Background()
	id, token := createTrip(t, env)
	an := Caller{Token: token, UserID: "user-an", Name: "An"}
	g, err := env.uc.CreateGroup(ctx, id, an, dto.CreateGroupDto{Name: "G"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.uc.SetPayout(ctx, id, g.Members[0].ID, an, dto.PayoutDto{BankBIN: "970436", AccountNumber: "0123456789"}); err != nil {
		t.Fatal(err)
	}
	env.uc.now = func() time.Time { return testNow.AddDate(0, 3, 0) }
	costs, err := env.uc.ListCosts(ctx, id, an, "vi")
	if err != nil || len(costs.Payouts) != 0 {
		t.Fatalf("expired bank details are never shown: %+v %v", costs.Payouts, err)
	}
	if n, err := env.uc.PurgePayouts(ctx); err != nil || n != 1 {
		t.Fatalf("purged %d (%v)", n, err)
	}
}
