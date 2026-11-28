package usecases

import (
	"context"
	"errors"
	"slices"
	"strings"

	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// CreateTrip saves the wizard as a draft trip (E2-S1) and returns its edit token for the cookie.
// Anonymous drafts are allowed; Epic 8 will attach them to an account on login.
func (uc *ItineraryUseCases) CreateTrip(ctx context.Context, caller Caller, in dto.CreateTripDto) (dto.TripDetailDto, string, error) {
	dest, err := uc.catalog.FindPlanningDestination(ctx, in.Destination)
	if errors.Is(err, discoveryin.ErrDestinationNotFound) {
		return dto.TripDetailDto{}, "", exceptions.ErrNotFound("Destination not found", err)
	}
	if err != nil {
		return dto.TripDetailDto{}, "", exceptions.ErrInternalServerError("Failed to load destination", err)
	}

	start, err := rules.ParseDate(in.StartDate)
	if err != nil {
		return dto.TripDetailDto{}, "", exceptions.ErrBadRequest("start_date must be YYYY-MM-DD", err)
	}
	trip := &entity.Trip{
		ID:                uc.newID(),
		DestinationID:     dest.ID,
		StartDate:         start,
		Days:              in.Days,
		Nights:            in.Days - 1,
		OriginCity:        entity.OriginCity(in.OriginCity),
		PartySize:         in.PartySize,
		BudgetLevel:       entity.BudgetLevel(in.BudgetLevel),
		Pace:              entity.Pace(in.Pace),
		Interests:         dedupe(in.Interests),
		MustVisitPlaceIDs: dedupe(in.MustVisitPlaceIDs),
		ArriveMin:         rules.DefaultArriveMin,
		DepartMin:         rules.DefaultDepartMin,
		Status:            entity.TripDraft,
	}
	if in.CustomDuration && in.Nights != nil {
		trip.Nights = *in.Nights
	}
	if err := applyTimes(trip, in.ArriveTime, in.DepartTime); err != nil {
		return dto.TripDetailDto{}, "", err
	}
	if errs := rules.ValidateTrip(trip, in.CustomDuration, uc.now()); len(errs) > 0 {
		return dto.TripDetailDto{}, "", exceptions.ErrBadRequest(strings.Join(errs, "; "), nil)
	}
	if err := uc.checkMustVisit(ctx, dest.ID, trip.MustVisitPlaceIDs); err != nil {
		return dto.TripDetailDto{}, "", err
	}

	token, hash, err := newEditToken()
	if err != nil {
		return dto.TripDetailDto{}, "", exceptions.ErrInternalServerError("Failed to create trip", err)
	}
	trip.EditTokenHash = hash
	if caller.SignedIn() {
		trip.OwnerID = &caller.UserID // signed in: the trip belongs to the account (the token still opens it until then)
	}
	if err := uc.trips.Create(ctx, trip); err != nil {
		return dto.TripDetailDto{}, "", exceptions.ErrInternalServerError("Failed to create trip", err)
	}
	detail, err := uc.detailFor(ctx, &tripAccess{trip: trip, owner: true}, in.Lang)
	return detail, token, err
}

func applyTimes(trip *entity.Trip, arrive, depart string) error {
	if arrive != "" {
		m, ok := rules.ParseHHMM(arrive)
		if !ok {
			return exceptions.ErrBadRequest("arrive_time must be HH:MM", nil)
		}
		trip.ArriveMin = m
	}
	if depart != "" {
		m, ok := rules.ParseHHMM(depart)
		if !ok {
			return exceptions.ErrBadRequest("depart_time must be HH:MM", nil)
		}
		trip.DepartMin = m
	}
	return nil
}

// checkMustVisit rejects must-visit places that are not visible places of the trip's destination.
func (uc *ItineraryUseCases) checkMustVisit(ctx context.Context, destinationID string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	found, err := uc.catalog.GetPlanningPlaces(ctx, ids)
	if err != nil {
		return exceptions.ErrInternalServerError("Failed to load places", err)
	}
	for _, id := range ids {
		p, ok := found[id]
		if !ok || p.Hidden || p.DestinationID != destinationID {
			return exceptions.ErrBadRequest("must_visit_place_ids contains a place outside this destination: "+id, nil)
		}
	}
	return nil
}

func dedupe(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}
