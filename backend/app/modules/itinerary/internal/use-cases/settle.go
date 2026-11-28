package usecases

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// Settle up (Epic 7). The app never holds money nor reads bank accounts (Epic 6 and SePay were cut): members share
// where they want to be paid back, for this trip only, and record the transfers they make to each other.

const (
	payoutKeep        = 30 * 24 * time.Hour // bank details are kept until 30 days after the trip ends...
	payoutMinKeep     = 7 * 24 * time.Hour  // ...or at least a week from now, to settle a trip that ended long ago
	MaxPayoutImageLen = 1 << 20             // a QR image is downsized in the browser; 1 MB is plenty
)

var payoutImageTypes = map[string]bool{"image/png": true, "image/jpeg": true, "image/webp": true}

// actsFor says whether the caller may act for a member: themselves, or the owner/treasurer for a member without an
// account (who cannot sign in to do it).
func actsFor(a *tripAccess, m *entity.Member) bool {
	if a.member != nil && a.member.ID == m.ID {
		return true
	}
	return a.canManageCosts() && m.IsGuest()
}

func payoutExpiry(trip *entity.Trip, now time.Time) time.Time {
	keep := trip.StartDate.AddDate(0, 0, trip.Days).Add(payoutKeep)
	if soonest := now.Add(payoutMinKeep); keep.Before(soonest) {
		return soonest
	}
	return keep
}

func payoutImageURL(tripID string, p entity.Payout) string {
	return fmt.Sprintf("/api/v1/trips/%s/payouts/%s/image?v=%d", tripID, p.MemberID, p.UpdatedAt.Unix())
}

// payoutTarget loads the joined member whose payout the caller wants to change.
func (uc *ItineraryUseCases) payoutTarget(ctx context.Context, tripID, memberID string, caller Caller) (*tripAccess, *entity.Member, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needView)
	if err != nil {
		return nil, nil, err
	}
	if a.member == nil {
		return nil, nil, exceptions.ErrForbidden("Only members of the group can share bank details", nil)
	}
	members, err := uc.groups.ListMembers(ctx, a.trip.ID)
	if err != nil {
		return nil, nil, exceptions.ErrInternalServerError("Failed to load members", err)
	}
	m := findMember(members, memberID)
	if m == nil || m.Status != entity.MemberJoined {
		return nil, nil, errMemberAbsent
	}
	if !actsFor(a, m) {
		return nil, nil, exceptions.ErrForbidden("You can only change your own bank details", nil)
	}
	return a, m, nil
}

// SetPayout keeps where a member is paid back (E7-S6): the bank and account read from their VietQR, or typed by hand.
// A QR that is not a bank QR is refused with 422 so the browser can keep the image instead (SetPayoutImage).
func (uc *ItineraryUseCases) SetPayout(ctx context.Context, tripID, memberID string, caller Caller, in dto.PayoutDto) (dto.CostsDto, error) {
	a, m, err := uc.payoutTarget(ctx, tripID, memberID, caller)
	if err != nil {
		return dto.CostsDto{}, err
	}
	var acc rules.BankAccount
	if strings.TrimSpace(in.QR) != "" {
		if acc, err = rules.ParseVietQR(in.QR); err != nil {
			return dto.CostsDto{}, exceptions.ErrUnprocessable(err.Error(), nil)
		}
	} else {
		acc = rules.BankAccount{BIN: in.BankBIN, Account: strings.ToUpper(strings.ReplaceAll(in.AccountNumber, " ", ""))}
		if _, ok := rules.BankByBIN(acc.BIN); !ok {
			return dto.CostsDto{}, exceptions.ErrBadRequest("choose a bank from the list", nil)
		}
		if err := rules.ValidateAccount(acc.Account); err != nil {
			return dto.CostsDto{}, exceptions.ErrBadRequest(err.Error(), nil)
		}
	}
	name := strings.TrimSpace(in.AccountName)
	if name == "" {
		name = acc.Name
	}
	p := &entity.Payout{TripID: a.trip.ID, MemberID: m.ID, Kind: entity.PayoutBank, BankBIN: acc.BIN,
		AccountNumber: acc.Account, AccountName: strings.ToUpper(name), ExpiresAt: payoutExpiry(a.trip, uc.now())}
	if err := uc.groups.SavePayout(ctx, p); err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to save bank details", err)
	}
	return uc.costs(ctx, a, in.Lang)
}

// SetPayoutImage keeps a QR image that is not a bank QR (an e-wallet, or a code the browser could not read), shown
// to payers as uploaded. The image type is sniffed, never trusted from the upload.
func (uc *ItineraryUseCases) SetPayoutImage(ctx context.Context, tripID, memberID string, caller Caller, image []byte, lang string) (dto.CostsDto, error) {
	a, m, err := uc.payoutTarget(ctx, tripID, memberID, caller)
	if err != nil {
		return dto.CostsDto{}, err
	}
	if len(image) == 0 || len(image) > MaxPayoutImageLen {
		return dto.CostsDto{}, exceptions.ErrBadRequest("the image must be at most 1 MB", nil)
	}
	kind := http.DetectContentType(image)
	if !payoutImageTypes[kind] {
		return dto.CostsDto{}, exceptions.ErrBadRequest("upload a PNG, JPEG or WebP image", nil)
	}
	p := &entity.Payout{TripID: a.trip.ID, MemberID: m.ID, Kind: entity.PayoutImage, Image: image, ImageType: kind,
		ExpiresAt: payoutExpiry(a.trip, uc.now())}
	if err := uc.groups.SavePayout(ctx, p); err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to save the QR image", err)
	}
	return uc.costs(ctx, a, lang)
}

func (uc *ItineraryUseCases) DeletePayout(ctx context.Context, tripID, memberID string, caller Caller, lang string) (dto.CostsDto, error) {
	a, m, err := uc.payoutTarget(ctx, tripID, memberID, caller)
	if err != nil {
		return dto.CostsDto{}, err
	}
	if err := uc.groups.DeletePayout(ctx, a.trip.ID, m.ID); err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to delete bank details", err)
	}
	return uc.costs(ctx, a, lang)
}

// PayoutImage returns a member's QR image to the group's members.
func (uc *ItineraryUseCases) PayoutImage(ctx context.Context, tripID, memberID string, caller Caller) ([]byte, string, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needView)
	if err != nil {
		return nil, "", err
	}
	if a.member == nil {
		return nil, "", exceptions.ErrForbidden("Only members of the group can see bank details", nil)
	}
	p, err := uc.groups.FindPayout(ctx, a.trip.ID, memberID, uc.now())
	if errors.Is(err, domain.ErrNotFound) || (err == nil && p.Kind != entity.PayoutImage) {
		return nil, "", exceptions.ErrNotFound("QR image not found", nil)
	}
	if err != nil {
		return nil, "", exceptions.ErrInternalServerError("Failed to load the QR image", err)
	}
	return p.Image, p.ImageType, nil
}

// RecordPayment notes money one member gave another (E7-S5): a settle-up transfer, or cash handed to the treasurer.
// The payer, the receiver or the owner/treasurer may record it; it is confirmed at once when the receiver (or the
// owner/treasurer for a receiver without an account) records it, otherwise it waits for the receiver.
func (uc *ItineraryUseCases) RecordPayment(ctx context.Context, tripID string, caller Caller, in dto.PaymentDto) (dto.CostsDto, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needView)
	if err != nil {
		return dto.CostsDto{}, err
	}
	if a.member == nil {
		return dto.CostsDto{}, exceptions.ErrForbidden("Only members of the group can record payments", nil)
	}
	members, err := uc.groups.ListMembers(ctx, a.trip.ID)
	if err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to load members", err)
	}
	from, to := findMember(members, in.From), findMember(members, in.To)
	switch {
	case from == nil || to == nil || from.Status != entity.MemberJoined || to.Status != entity.MemberJoined:
		return dto.CostsDto{}, exceptions.ErrBadRequest("both people must be members of the group", nil)
	case from.ID == to.ID:
		return dto.CostsDto{}, exceptions.ErrBadRequest("a member cannot pay themselves", nil)
	case a.member.ID != from.ID && a.member.ID != to.ID && !a.canManageCosts():
		return dto.CostsDto{}, exceptions.ErrForbidden("Only the payer, the receiver, the owner or the treasurer can record a payment", nil)
	}
	p := &entity.Payment{TripID: a.trip.ID, From: from.ID, To: to.ID, AmountVnd: in.AmountVnd, Status: entity.PaymentSent,
		Note: strings.TrimSpace(in.Note), CreatedBy: a.member.ID}
	if actsFor(a, to) {
		now := uc.now()
		p.Status, p.ConfirmedAt = entity.PaymentConfirmed, &now
	}
	if err := uc.groups.AddPayment(ctx, p); err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to record the payment", err)
	}
	uc.activity(ctx, a.trip.ID, a.member.Name, "payment_"+string(p.Status), paymentParams(p, from, to))
	if p.Status == entity.PaymentConfirmed {
		uc.settleIfDone(ctx, a)
	}
	return uc.costs(ctx, a, in.Lang)
}

func paymentParams(p *entity.Payment, from, to *entity.Member) map[string]string {
	return map[string]string{"from": from.Name, "to": to.Name, "amount": strconv.FormatInt(p.AmountVnd, 10)}
}

// paymentFor loads a payment and its two members.
func (uc *ItineraryUseCases) paymentFor(ctx context.Context, a *tripAccess, paymentID string) (*entity.Payment, *entity.Member, *entity.Member, error) {
	p, err := uc.groups.FindPayment(ctx, a.trip.ID, paymentID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil, nil, exceptions.ErrNotFound("Payment not found", nil)
	}
	if err != nil {
		return nil, nil, nil, exceptions.ErrInternalServerError("Failed to load the payment", err)
	}
	members, err := uc.groups.ListMembers(ctx, a.trip.ID)
	if err != nil {
		return nil, nil, nil, exceptions.ErrInternalServerError("Failed to load members", err)
	}
	from, to := findMember(members, p.From), findMember(members, p.To)
	if from == nil || to == nil {
		return nil, nil, nil, exceptions.ErrNotFound("Payment not found", nil)
	}
	return p, from, to, nil
}

// ConfirmPayment: the receiver got the money.
func (uc *ItineraryUseCases) ConfirmPayment(ctx context.Context, tripID, paymentID string, caller Caller, lang string) (dto.CostsDto, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needView)
	if err != nil {
		return dto.CostsDto{}, err
	}
	p, from, to, err := uc.paymentFor(ctx, a, paymentID)
	if err != nil {
		return dto.CostsDto{}, err
	}
	if !actsFor(a, to) {
		return dto.CostsDto{}, exceptions.ErrForbidden("Only the receiver can confirm a payment", nil)
	}
	if p.Status != entity.PaymentConfirmed {
		if err := uc.groups.ConfirmPayment(ctx, a.trip.ID, p.ID, uc.now()); err != nil {
			return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to confirm the payment", err)
		}
		uc.activity(ctx, a.trip.ID, actorName(a, caller), "payment_confirmed", paymentParams(p, from, to))
		uc.settleIfDone(ctx, a)
	}
	return uc.costs(ctx, a, lang)
}

// DeletePayment removes a wrong or unreceived payment: the receiver or the owner/treasurer at any time, the payer
// while it is not confirmed.
func (uc *ItineraryUseCases) DeletePayment(ctx context.Context, tripID, paymentID string, caller Caller, lang string) (dto.CostsDto, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needView)
	if err != nil {
		return dto.CostsDto{}, err
	}
	p, from, to, err := uc.paymentFor(ctx, a, paymentID)
	if err != nil {
		return dto.CostsDto{}, err
	}
	if !canDeletePayment(a, p, from, to) {
		return dto.CostsDto{}, exceptions.ErrForbidden("Only the receiver, the owner or the treasurer can remove a confirmed payment", nil)
	}
	if err := uc.groups.DeletePayment(ctx, a.trip.ID, p.ID); err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to remove the payment", err)
	}
	uc.activity(ctx, a.trip.ID, actorName(a, caller), "payment_deleted", paymentParams(p, from, to))
	return uc.costs(ctx, a, lang)
}

func canDeletePayment(a *tripAccess, p *entity.Payment, from, to *entity.Member) bool {
	if a.member == nil {
		return false
	}
	if a.canManageCosts() || actsFor(a, to) {
		return true
	}
	return p.Status == entity.PaymentSent && actsFor(a, from)
}

// settleIfDone forgets everyone's bank details as soon as nothing is left to pay (E7-S6 privacy).
func (uc *ItineraryUseCases) settleIfDone(ctx context.Context, a *tripAccess) {
	members, err := uc.groups.ListMembers(ctx, a.trip.ID)
	if err != nil {
		return
	}
	notes, err := uc.groups.ListNotes(ctx, a.trip.ID)
	if err != nil {
		return
	}
	payments, err := uc.groups.ListPayments(ctx, a.trip.ID)
	if err != nil {
		return
	}
	if !rules.Settled(rules.BuildBill(memberIDs(members), notes, payments), payments) {
		return
	}
	if err := uc.groups.DeleteTripPayouts(ctx, a.trip.ID); err != nil {
		uc.logger.Warn().Err(err).Str("trip", a.trip.ID).Msg("failed to delete payouts of a settled trip")
	}
	uc.activity(ctx, a.trip.ID, "", "settled", nil)
}

func memberIDs(members []entity.Member) []string {
	out := make([]string, 0, len(members))
	for _, m := range members {
		out = append(out, m.ID)
	}
	return out
}

// settleView adds the settle-up part of the costs page: payments, payouts (members only) and the transfers left,
// each with the receiver's QR for exactly that amount.
func (uc *ItineraryUseCases) settleView(ctx context.Context, a *tripAccess, members []entity.Member, payments []entity.Payment, out *dto.CostsDto) error {
	byID := map[string]*entity.Member{}
	for i := range members {
		byID[members[i].ID] = &members[i]
	}
	out.Payments = make([]dto.PaymentViewDto, 0, len(payments))
	for i := range payments {
		p := &payments[i]
		from, to := byID[p.From], byID[p.To]
		if from == nil || to == nil {
			continue
		}
		out.Payments = append(out.Payments, dto.PaymentViewDto{
			ID: p.ID, From: p.From, To: p.To, AmountVnd: p.AmountVnd, Status: string(p.Status), Note: p.Note,
			CreatedAt: p.CreatedAt, ConfirmedAt: p.ConfirmedAt,
			CanConfirm: a.member != nil && p.Status == entity.PaymentSent && actsFor(a, to),
			CanDelete:  canDeletePayment(a, p, from, to),
		})
	}
	out.Settled = rules.Settled(out.Bill, payments)

	payouts := map[string]entity.Payout{}
	out.Payouts = []dto.PayoutViewDto{}
	if a.member != nil {
		list, err := uc.groups.ListPayouts(ctx, a.trip.ID, uc.now())
		if err != nil {
			return err
		}
		for _, p := range list {
			m := byID[p.MemberID]
			if m == nil || m.Status != entity.MemberJoined {
				continue
			}
			payouts[p.MemberID] = p
			v := dto.PayoutViewDto{MemberID: p.MemberID, Kind: string(p.Kind), ExpiresAt: p.ExpiresAt, CanEdit: actsFor(a, m)}
			if p.Kind == entity.PayoutBank {
				v.BankBIN, v.BankName, v.AccountNumber, v.AccountName = p.BankBIN, rules.BankLabel(p.BankBIN), p.AccountNumber, p.AccountName
			} else {
				v.ImageURL = payoutImageURL(a.trip.ID, p)
			}
			out.Payouts = append(out.Payouts, v)
		}
	}

	out.Settle = make([]dto.SettleTransferDto, 0, len(out.Bill.Transfers))
	for _, t := range out.Bill.Transfers {
		from := byID[t.From]
		if from == nil {
			continue
		}
		v := dto.SettleTransferDto{
			From: t.From, To: t.To, AmountVnd: t.AmountVnd,
			Memo:      rules.TransferMemo("DIDAU " + from.Code + " " + from.Name),
			CanRecord: a.member != nil && (actsFor(a, from) || a.member.ID == t.To || a.canManageCosts()),
		}
		if p, ok := payouts[t.To]; ok {
			if p.Kind == entity.PayoutBank {
				v.QR = rules.BuildVietQR(rules.BankAccount{BIN: p.BankBIN, Account: p.AccountNumber}, t.AmountVnd, v.Memo)
			} else {
				v.ImageURL = payoutImageURL(a.trip.ID, p)
			}
		}
		out.Settle = append(out.Settle, v)
	}
	return nil
}

// PurgePayouts deletes bank details past their expiry (the worker runs it; reads already ignore them).
func (uc *ItineraryUseCases) PurgePayouts(ctx context.Context) (int64, error) {
	return uc.groups.PurgeExpiredPayouts(ctx, uc.now())
}
