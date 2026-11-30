package usecases

import (
	"context"
	"slices"
	"strings"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	transportin "github.com/longtk26/travel-planning/backend/app/modules/transport/ports/in"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// errNoTransportAbroad: the catalog only knows Vietnamese prices, apps and operators.
var errNoTransportAbroad = exceptions.ErrNotFound("There is no transport information outside Vietnam", nil)

// GetTripTransport is the trip's transport page (E3-S1/S2/S3/S5): options for its origin, local estimates with
// the itinerary's real distances, and the current choice.
func (uc *ItineraryUseCases) GetTripTransport(ctx context.Context, tripID string, caller Caller, lang string) (dto.TripTransportDto, error) {
	a, err := uc.authorize(ctx, tripID, caller, needView)
	if err != nil {
		return dto.TripTransportDto{}, err
	}
	trip := a.trip
	return uc.tripTransport(ctx, trip, normLang(lang))
}

func (uc *ItineraryUseCases) tripTransport(ctx context.Context, trip *entity.Trip, lang string) (dto.TripTransportDto, error) {
	itinerary, err := uc.trips.GetItinerary(ctx, trip)
	if err != nil {
		return dto.TripTransportDto{}, exceptions.ErrInternalServerError("Failed to load itinerary", err)
	}
	pc, err := uc.loadReferencedContext(ctx, trip, placeIDs(itinerary.Days))
	if err != nil {
		return dto.TripTransportDto{}, err
	}
	if pc.destination.Abroad {
		return dto.TripTransportDto{}, errNoTransportAbroad
	}
	g := uc.guide(ctx, trip, lang)
	if g == nil {
		return dto.TripTransportDto{}, exceptions.ErrServiceUnavailable("Transport information is unavailable, try again later", nil)
	}
	return dto.TripTransportDto{
		Trip:    uc.tripDto(trip, pc, lang),
		Guide:   *g,
		Local:   pc.recommendLocal(pc.withStay(itinerary.Days)),
		HasPlan: trip.ItineraryVersion > 0,
	}, nil
}

// SaveTripTransport stores the choice (E3-S1/S2/S5). The outbound route sets the day-1 arrival time and the
// arrival transfer its length; the return route sets the last-day departure and the time needed to get there
// and board. An existing itinerary is re-timed around them as a new version (undo restores the old one).
func (uc *ItineraryUseCases) SaveTripTransport(ctx context.Context, tripID string, caller Caller, in dto.SaveTransportDto) (dto.TripTransportDto, error) {
	a, err := uc.authorize(ctx, tripID, caller, needEdit)
	if err != nil {
		return dto.TripTransportDto{}, err
	}
	trip := a.trip
	lang := normLang(in.Lang)
	dest, err := uc.destination(ctx, trip.DestinationID)
	if err != nil {
		return dto.TripTransportDto{}, err
	}
	if dest.Abroad {
		return dto.TripTransportDto{}, errNoTransportAbroad
	}
	g := uc.guide(ctx, trip, lang)
	if g == nil {
		return dto.TripTransportDto{}, exceptions.ErrServiceUnavailable("Transport information is unavailable, try again later", nil)
	}

	choice := entity.TransportChoice{ArrivalTransfer: in.ArrivalTransfer, LocalMode: in.LocalMode}
	if in.Outbound != nil {
		id, depart, err := routeChoice(g, in.Outbound, "outbound")
		if err != nil {
			return dto.TripTransportDto{}, err
		}
		choice.OutboundRouteID, choice.OutboundDepartMin = &id, &depart
	}
	if in.Return != nil {
		id, depart, err := routeChoice(g, in.Return, "return")
		if err != nil {
			return dto.TripTransportDto{}, err
		}
		choice.ReturnRouteID, choice.ReturnDepartMin = &id, &depart
	}
	if choice.ArrivalTransfer != "" {
		o, _ := g.Route(deref(choice.OutboundRouteID))
		if o.ArrivalPoint == nil || !slices.ContainsFunc(o.ArrivalPoint.Transfers, func(t transportin.Transfer) bool { return t.Mode == choice.ArrivalTransfer }) {
			return dto.TripTransportDto{}, exceptions.ErrBadRequest("arrival_transfer is not offered at the outbound route's arrival point", nil)
		}
	}
	if choice.LocalMode != "" {
		local := uc.localModel(ctx, dest)
		if local == nil {
			return dto.TripTransportDto{}, exceptions.ErrServiceUnavailable("Transport information is unavailable, try again later", nil)
		}
		if _, _, ok := local.LegCost(choice.LocalMode, trip.PartySize, 1000); !ok {
			return dto.TripTransportDto{}, exceptions.ErrBadRequest("local_mode is not available at this destination", nil)
		}
	}

	before := *trip
	trip.Transport = choice
	rt := resolveTransport(choice, g)
	trip.ArriveBlockMin, trip.DepartBlockMin = rt.blocks()
	if rt.outbound != nil {
		trip.ArriveMin = (rt.outDepart + rt.outbound.DurationMin) % rules.MinutesPerDay
	}
	if rt.ret != nil {
		trip.DepartMin = max(rt.retDepart, 1)
		trip.DepartBlockMin = min(trip.DepartBlockMin, trip.DepartMin) // a departure just after midnight
	}
	if errs := rules.ValidateTrip(trip, trip.Nights != trip.Days-1, trip.StartDate); len(errs) > 0 {
		return dto.TripTransportDto{}, exceptions.ErrBadRequest(strings.Join(errs, "; "), nil)
	}
	if err := uc.trips.UpdateSettings(ctx, trip); err != nil {
		return dto.TripTransportDto{}, exceptions.ErrInternalServerError("Failed to save transport", err)
	}

	timesChanged := before.ArriveMin != trip.ArriveMin || before.DepartMin != trip.DepartMin ||
		blockOr(before.ArriveBlockMin, rules.ArriveBlockMin) != trip.ArriveBlockMin ||
		blockOr(before.DepartBlockMin, rules.DepartBlockMin) != trip.DepartBlockMin
	if trip.ItineraryVersion > 0 && timesChanged {
		if err := uc.refitItinerary(ctx, trip); err != nil {
			return dto.TripTransportDto{}, err
		}
	}
	saved, err := uc.trips.FindByID(ctx, trip.ID)
	if err != nil {
		return dto.TripTransportDto{}, exceptions.ErrInternalServerError("Failed to load trip", err)
	}
	return uc.tripTransport(ctx, saved, lang)
}

// refitItinerary moves the arrival/departure items of the first and last day to the new times.
func (uc *ItineraryUseCases) refitItinerary(ctx context.Context, trip *entity.Trip) error {
	itinerary, err := uc.trips.GetItinerary(ctx, trip)
	if err != nil {
		return exceptions.ErrInternalServerError("Failed to load itinerary", err)
	}
	pc, err := uc.loadReferencedContext(ctx, trip, placeIDs(itinerary.Days))
	if err != nil {
		return err
	}
	days := pc.withStay(itinerary.Days)
	for _, d := range []int{0, len(days) - 1} {
		if d < 0 || d >= len(pc.frames) {
			continue
		}
		days[d].Items = rules.FitTransportItems(days[d].Items, pc.frames[d], pc.places, pc.constraints, pc.travel, uc.newID)
		if len(days) == 1 {
			break
		}
	}
	return uc.saveItinerary(ctx, domain.SaveItineraryInput{
		TripID: trip.ID, BaseVersion: trip.ItineraryVersion, Days: days, Reason: entity.ReasonEdit,
	})
}

func routeChoice(g *transportin.Guide, c *dto.RouteChoiceDto, which string) (string, int, error) {
	if _, ok := g.Route(c.RouteID); !ok {
		return "", 0, exceptions.ErrBadRequest(which+" route is not an option from this trip's departure city", nil)
	}
	m, ok := rules.ParseHHMM(c.DepartTime)
	if !ok {
		return "", 0, exceptions.ErrBadRequest(which+" depart_time must be HH:MM", nil)
	}
	return c.RouteID, m, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
