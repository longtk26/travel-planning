package usecases

import (
	"context"
	"errors"
	"slices"
	"strings"

	stayin "github.com/longtk26/travel-planning/backend/app/modules/accommodation/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// The chosen stay's location is Google content: it is put on check-in/out items in memory only (withStay) and
// removed before any save (withoutStayLocation), so it is never stored with the itinerary.

func (pc *planningContext) stayLocation() *entity.GeoPoint {
	if pc.stay == nil || pc.stay.Location == nil {
		return nil
	}
	return &entity.GeoPoint{Lat: pc.stay.Location.Lat, Lng: pc.stay.Location.Lng}
}

// withStay returns a copy of days whose check-in/out items are placed at the chosen stay.
func (pc *planningContext) withStay(days []entity.Day) []entity.Day {
	loc := pc.stayLocation()
	out := make([]entity.Day, len(days))
	for d, day := range days {
		out[d] = entity.Day{Index: day.Index, Items: slices.Clone(day.Items)}
		for i := range out[d].Items {
			if out[d].Items[i].Type == entity.ItemAccommodation {
				out[d].Items[i].Location = loc
			}
		}
	}
	return out
}

func withoutStayLocation(days []entity.Day) []entity.Day {
	out := make([]entity.Day, len(days))
	for d, day := range days {
		out[d] = entity.Day{Index: day.Index, Items: slices.Clone(day.Items)}
		for i := range out[d].Items {
			if out[d].Items[i].Type == entity.ItemAccommodation {
				out[d].Items[i].Location = nil
			}
		}
	}
	return out
}

// stayQuery describes the trip to the stay catalog; days (optional) give the itinerary's stops for area fit.
func stayQuery(trip *entity.Trip, lang string, stops [][]stayin.GeoPoint) stayin.TripQuery {
	q := stayin.TripQuery{
		PartySize: trip.PartySize, Nights: trip.Nights, Budget: string(trip.BudgetLevel), DayStops: stops,
		Lang: normLang(lang), TripID: trip.ID,
	}
	if trip.Nights > 0 {
		q.CheckIn = trip.StartDate.Format("2006-01-02")
		q.CheckOut = trip.StartDate.AddDate(0, 0, trip.Nights).Format("2006-01-02")
	}
	return q
}

// dayStops lists the located stops of each day (activities, meals, custom pins), not the stay or the stations.
func dayStops(days []entity.Day, places map[string]*entity.PlaceFacts) [][]stayin.GeoPoint {
	out := make([][]stayin.GeoPoint, len(days))
	for d, day := range days {
		out[d] = []stayin.GeoPoint{}
		for i := range day.Items {
			it := &day.Items[i]
			if it.Type == entity.ItemAccommodation || it.Type == entity.ItemTransport {
				continue
			}
			if loc := rules.ItemLocation(it, places); loc != nil {
				out[d] = append(out[d], stayin.GeoPoint{Lat: loc.Lat, Lng: loc.Lng})
			}
		}
	}
	return out
}

// chosenStay loads the trip's stay priced for it; nil when none is chosen or it is no longer listed (hidden, or
// its Google content expired). Failures only hide the stay, so they are logged.
func (uc *ItineraryUseCases) chosenStay(ctx context.Context, trip *entity.Trip, lang string) *stayin.Stay {
	if uc.stays == nil || trip.Stay.AccommodationID == nil {
		return nil
	}
	s, err := uc.stays.Find(ctx, trip.DestinationID, *trip.Stay.AccommodationID, stayQuery(trip, lang, nil))
	if err != nil {
		if !errors.Is(err, stayin.ErrStayNotFound) {
			uc.logger.Warn().Err(err).Str("trip", trip.ID).Msg("stay unavailable")
		}
		return nil
	}
	return &s
}

// stayCost is the chosen stay's total for the trip and its units: the booked price when the traveller entered it,
// else the chosen room split. ok is false without a stay.
func stayCost(trip *entity.Trip, s *stayin.Stay) (total rules.PriceRange, units int, ok bool) {
	if s == nil {
		return rules.PriceRange{}, 0, false
	}
	option, _ := s.Option(trip.Stay.RoomOption)
	if trip.Stay.Booked && trip.Stay.ActualTotalVnd != nil {
		return rules.PriceRange{Min: *trip.Stay.ActualTotalVnd, Max: *trip.Stay.ActualTotalVnd}, option.Units, true
	}
	return rules.PriceRange{Min: option.Total.Min, Max: option.Total.Max}, option.Units, true
}

func stayChoiceDto(c entity.StayChoice) dto.StayChoiceDto {
	return dto.StayChoiceDto{AccommodationID: c.AccommodationID, RoomOption: c.RoomOption, Booked: c.Booked, ActualTotalVnd: c.ActualTotalVnd}
}

// stayInfo is the trip page's stay block: the chosen stay with its room split, else the top 3 (E4-S2).
func (uc *ItineraryUseCases) stayInfo(ctx context.Context, pc *planningContext, days []entity.Day, lang string) dto.TripStayInfoDto {
	trip := pc.trip
	// Destinations prepared on request have no stays to choose (places only).
	info := dto.TripStayInfoDto{Available: trip.Nights > 0 && !pc.destination.Requested, Booked: trip.Stay.Booked,
		Actual: trip.Stay.ActualTotalVnd, Top: []stayin.Stay{}}
	if !info.Available || uc.stays == nil {
		return info
	}
	if s := uc.chosenStay(ctx, trip, lang); s != nil {
		option, _ := s.Option(trip.Stay.RoomOption)
		info.Selected, info.Option = s, &option
		return info
	}
	rec, err := uc.stays.Recommend(ctx, trip.DestinationID, func() stayin.TripQuery {
		q := stayQuery(trip, lang, dayStops(days, pc.places))
		q.Limit = 3
		return q
	}())
	if err != nil {
		uc.logger.Warn().Err(err).Str("trip", trip.ID).Msg("stay recommendations unavailable")
		return info
	}
	info.Top = rec.Stays
	return info
}

// GetTripStay is the trip's "where to stay" page (E4-S1/S2/S3): areas ranked by the itinerary's travel, stays
// ranked and priced for the group and nights, and the current choice.
func (uc *ItineraryUseCases) GetTripStay(ctx context.Context, tripID string, caller Caller, in dto.StayFilterDto) (dto.TripStayDto, error) {
	a, err := uc.authorize(ctx, tripID, caller, needView)
	if err != nil {
		return dto.TripStayDto{}, err
	}
	trip := a.trip
	return uc.tripStay(ctx, trip, in)
}

func (uc *ItineraryUseCases) tripStay(ctx context.Context, trip *entity.Trip, in dto.StayFilterDto) (dto.TripStayDto, error) {
	lang := normLang(in.Lang)
	itinerary, err := uc.trips.GetItinerary(ctx, trip)
	if err != nil {
		return dto.TripStayDto{}, exceptions.ErrInternalServerError("Failed to load itinerary", err)
	}
	pc, err := uc.loadReferencedContext(ctx, trip, placeIDs(itinerary.Days))
	if err != nil {
		return dto.TripStayDto{}, err
	}
	if uc.stays == nil {
		return dto.TripStayDto{}, exceptions.ErrServiceUnavailable("Accommodation is unavailable, try again later", nil)
	}
	q := stayQuery(trip, lang, dayStops(itinerary.Days, pc.places))
	q.Area, q.Type, q.Limit = in.Area, in.Type, 40
	rec, err := uc.stays.Recommend(ctx, trip.DestinationID, q)
	if err != nil {
		return dto.TripStayDto{}, exceptions.ErrInternalServerError("Failed to load stays", err)
	}
	return dto.TripStayDto{
		Trip: uc.tripDto(trip, pc, lang), Recommendation: rec, Selected: uc.chosenStay(ctx, trip, lang),
		HasPlan: trip.ItineraryVersion > 0, OverfullDays: []int{},
	}, nil
}

// SaveTripStay stores the stay, the room split and, once booked, the price paid (E4-S2/S3/S4). The cost estimate
// follows; check-in and check-out are placed at the stay when the trip page loads.
func (uc *ItineraryUseCases) SaveTripStay(ctx context.Context, tripID string, caller Caller, in dto.SaveStayDto) (dto.TripStayDto, error) {
	a, err := uc.authorize(ctx, tripID, caller, needEdit)
	if err != nil {
		return dto.TripStayDto{}, err
	}
	trip := a.trip
	choice := entity.StayChoice{}
	if in.AccommodationID != nil {
		if trip.Nights == 0 {
			return dto.TripStayDto{}, exceptions.ErrBadRequest("a day trip has no night to stay", nil)
		}
		if uc.stays == nil {
			return dto.TripStayDto{}, exceptions.ErrServiceUnavailable("Accommodation is unavailable, try again later", nil)
		}
		s, err := uc.stays.Find(ctx, trip.DestinationID, *in.AccommodationID, stayQuery(trip, in.Lang, nil))
		if errors.Is(err, stayin.ErrStayNotFound) {
			return dto.TripStayDto{}, exceptions.ErrBadRequest("accommodation_id is not a stay of this destination", nil)
		}
		if err != nil {
			return dto.TripStayDto{}, exceptions.ErrInternalServerError("Failed to load stay", err)
		}
		if in.RoomOption != "" && !slices.ContainsFunc(s.RoomOptions, func(o stayin.RoomOption) bool { return o.Code == in.RoomOption }) {
			return dto.TripStayDto{}, exceptions.ErrBadRequest("room_option is not offered for this stay and group", nil)
		}
		choice = entity.StayChoice{AccommodationID: in.AccommodationID, RoomOption: in.RoomOption, Booked: in.Booked}
		if in.Booked {
			choice.ActualTotalVnd = in.ActualTotalVnd
		}
	} else if in.Booked || in.ActualTotalVnd != nil || strings.TrimSpace(in.RoomOption) != "" {
		return dto.TripStayDto{}, exceptions.ErrBadRequest("choose a stay first", nil)
	}
	moved := deref(trip.Stay.AccommodationID) != deref(choice.AccommodationID)
	trip.Stay = choice
	if err := uc.trips.UpdateSettings(ctx, trip); err != nil {
		return dto.TripStayDto{}, exceptions.ErrInternalServerError("Failed to save stay", err)
	}
	overfull := []int{}
	if moved && trip.ItineraryVersion > 0 {
		if overfull, err = uc.reflowStayDays(ctx, trip); err != nil {
			return dto.TripStayDto{}, err
		}
	}
	saved, err := uc.trips.FindByID(ctx, trip.ID)
	if err != nil {
		return dto.TripStayDto{}, exceptions.ErrInternalServerError("Failed to load trip", err)
	}
	out, err := uc.tripStay(ctx, saved, dto.StayFilterDto{Lang: in.Lang})
	out.OverfullDays = overfull
	return out, err
}

// reflowStayDays makes room for the travel to and from the new stay on the days with a check-in or check-out: items
// are pushed later only where the gap is too short. Saved as a new version (undo).
// Returns the re-timed days that now have hard violations.
func (uc *ItineraryUseCases) reflowStayDays(ctx context.Context, trip *entity.Trip) ([]int, error) {
	itinerary, err := uc.trips.GetItinerary(ctx, trip)
	if err != nil {
		return nil, exceptions.ErrInternalServerError("Failed to load itinerary", err)
	}
	pc, err := uc.loadReferencedContext(ctx, trip, placeIDs(itinerary.Days))
	if err != nil {
		return nil, err
	}
	days := pc.withStay(itinerary.Days)
	changed := false
	for d := range days {
		if !slices.ContainsFunc(days[d].Items, func(it entity.Item) bool { return it.Type == entity.ItemAccommodation }) {
			continue
		}
		days[d].Items = rules.MakeRoomForTravel(days[d].Items, pc.places, pc.constraints, pc.travel)
		changed = true
	}
	if !changed {
		return []int{}, nil
	}
	overfull := []int{}
	for _, v := range pc.validate(days) {
		if v.Severity == rules.SeverityError && !slices.Contains(overfull, v.DayIndex) {
			overfull = append(overfull, v.DayIndex)
		}
	}
	slices.Sort(overfull)
	return overfull, uc.saveItinerary(ctx, domain.SaveItineraryInput{
		TripID: trip.ID, BaseVersion: trip.ItineraryVersion, Days: days, Reason: entity.ReasonEdit,
	})
}
