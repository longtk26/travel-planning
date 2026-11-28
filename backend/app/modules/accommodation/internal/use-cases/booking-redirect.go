package usecases

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// BookingRedirect records the click (best effort: a failed insert never blocks the traveller) and returns the
// channel's search link for the stay, dates and guests, with our affiliate id when configured (E4-S4).
func (uc *AccommodationUseCases) BookingRedirect(ctx context.Context, stayID string, q dto.BookQueryDto) (string, error) {
	if _, err := uuid.Parse(stayID); err != nil {
		return "", exceptions.ErrNotFound("Stay not found", err)
	}
	s, err := uc.stays.FindVisible(ctx, stayID, uc.now())
	if errors.Is(err, domain.ErrNotFound) {
		return "", exceptions.ErrNotFound("Stay not found", err)
	}
	if err != nil {
		return "", exceptions.ErrInternalServerError("Failed to load stay", err)
	}
	lang := normLang(q.Lang)
	destination := ""
	if d, err := uc.places.FindPlanningDestinationByID(ctx, s.DestinationID); err == nil {
		destination = destinationName(d, lang)
	}
	checkIn, checkOut := q.CheckIn, q.CheckOut
	if checkIn == "" || checkOut == "" || checkOut <= checkIn {
		checkIn, checkOut = "", ""
	}
	link, affiliate, ok := rules.BookingURL(q.Channel, rules.BookingRequest{
		Name: s.DisplayName(), Destination: destination, CheckIn: checkIn, CheckOut: checkOut,
		Adults: q.Adults, Rooms: q.Rooms, Lang: lang,
	}, uc.settings.Affiliates)
	if !ok {
		return "", exceptions.ErrBadRequest("unknown booking channel", nil)
	}
	var trip *string
	if q.Trip != "" {
		trip = &q.Trip
	}
	if err := uc.stays.RecordClick(context.WithoutCancel(ctx), s.ID, q.Channel, trip, affiliate); err != nil {
		uc.logger.Warn().Err(err).Str("stay", s.ID).Msg("failed to record booking click")
	}
	return link, nil
}
