package usecases

import (
	"context"
	"strings"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// UpdateTrip changes trip settings. The itinerary is kept; the cost estimate and the validation follow the new
// values (e.g. party size, budget, pace limits) and the traveller can regenerate.
func (uc *ItineraryUseCases) UpdateTrip(ctx context.Context, tripID string, caller Caller, in dto.UpdateTripDto) (dto.TripDetailDto, error) {
	a, err := uc.authorize(ctx, tripID, caller, needEdit)
	if err != nil {
		return dto.TripDetailDto{}, err
	}
	trip := a.trip
	before := *trip
	if in.StartDate != nil {
		start, err := rules.ParseDate(*in.StartDate)
		if err != nil {
			return dto.TripDetailDto{}, exceptions.ErrBadRequest("start_date must be YYYY-MM-DD", err)
		}
		trip.StartDate = start
	}
	if in.OriginCity != nil {
		trip.OriginCity = entity.OriginCity(*in.OriginCity)
	}
	if in.PartySize != nil {
		trip.PartySize = *in.PartySize
	}
	if in.BudgetLevel != nil {
		trip.BudgetLevel = entity.BudgetLevel(*in.BudgetLevel)
	}
	if in.Pace != nil {
		trip.Pace = entity.Pace(*in.Pace)
	}
	if in.Interests != nil {
		trip.Interests = dedupe(*in.Interests)
	}
	if in.MustVisitPlaceIDs != nil {
		trip.MustVisitPlaceIDs = dedupe(*in.MustVisitPlaceIDs)
		if err := uc.checkMustVisit(ctx, trip.DestinationID, trip.MustVisitPlaceIDs); err != nil {
			return dto.TripDetailDto{}, err
		}
	}
	arrive, depart := "", ""
	if in.ArriveTime != nil {
		arrive = *in.ArriveTime
	}
	if in.DepartTime != nil {
		depart = *in.DepartTime
	}
	if err := applyTimes(trip, arrive, depart); err != nil {
		return dto.TripDetailDto{}, err
	}
	clearStaleTransport(&before, trip)

	// A trip may keep its original start date once it is in the past; only a changed date must be today or later.
	now := uc.now()
	if in.StartDate == nil {
		now = trip.StartDate
	}
	customNights := trip.Nights != trip.Days-1
	if errs := rules.ValidateTrip(trip, customNights, now); len(errs) > 0 {
		return dto.TripDetailDto{}, exceptions.ErrBadRequest(strings.Join(errs, "; "), nil)
	}
	if err := uc.trips.UpdateSettings(ctx, trip); err != nil {
		return dto.TripDetailDto{}, exceptions.ErrInternalServerError("Failed to update trip", err)
	}
	return uc.detailFor(ctx, a, in.Lang)
}

// clearStaleTransport drops intercity choices that no longer match the trip (Epic 3): another departure city
// invalidates both routes; a hand-set arrival or departure time replaces that route's time.
func clearStaleTransport(before, trip *entity.Trip) {
	c := &trip.Transport
	clearOutbound := func() {
		c.OutboundRouteID, c.OutboundDepartMin, c.ArrivalTransfer = nil, nil, ""
		trip.ArriveBlockMin = rules.ArriveBlockMin
	}
	clearReturn := func() {
		c.ReturnRouteID, c.ReturnDepartMin = nil, nil
		trip.DepartBlockMin = rules.DepartBlockMin
	}
	if trip.OriginCity != before.OriginCity {
		clearOutbound()
		clearReturn()
	}
	if trip.ArriveMin != before.ArriveMin && c.OutboundRouteID != nil {
		clearOutbound()
	}
	if trip.DepartMin != before.DepartMin && c.ReturnRouteID != nil {
		clearReturn()
	}
}
