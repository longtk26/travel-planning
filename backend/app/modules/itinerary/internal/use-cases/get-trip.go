package usecases

import (
	"context"
	"fmt"
	"net/url"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	transportin "github.com/longtk26/travel-planning/backend/app/modules/transport/ports/in"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
	"github.com/longtk26/travel-planning/backend/pkg/geo"
)

// GetTrip returns the trip page: timeline with live place data, travel legs, violations and the cost estimate.
func (uc *ItineraryUseCases) GetTrip(ctx context.Context, tripID string, caller Caller, lang string) (dto.TripDetailDto, error) {
	a, err := uc.authorize(ctx, tripID, caller, needView)
	if err != nil {
		return dto.TripDetailDto{}, err
	}
	return uc.detailFor(ctx, a, lang)
}

// tripDetail reloads the trip and builds the read model (used after every change).
func (uc *ItineraryUseCases) tripDetail(ctx context.Context, trip *entity.Trip, lang string) (dto.TripDetailDto, error) {
	trip, err := uc.trips.FindByID(ctx, trip.ID)
	if err != nil {
		return dto.TripDetailDto{}, exceptions.ErrInternalServerError("Failed to load trip", err)
	}
	itinerary, err := uc.trips.GetItinerary(ctx, trip)
	if err != nil {
		return dto.TripDetailDto{}, exceptions.ErrInternalServerError("Failed to load itinerary", err)
	}
	ids := append(placeIDs(itinerary.Days), trip.MustVisitPlaceIDs...)
	for _, n := range trip.Notices {
		if n.PlaceID != "" {
			ids = append(ids, n.PlaceID)
		}
	}
	pc, err := uc.loadReferencedContext(ctx, trip, ids)
	if err != nil {
		return dto.TripDetailDto{}, err
	}
	lang = normLang(lang)
	days := pc.withStay(itinerary.Days)
	var guide *transportin.Guide
	if !pc.destination.Abroad { // the guide lists Vietnamese ride apps and taxis
		guide = uc.guide(ctx, trip, lang)
	}
	out := uc.buildDetail(pc, days, lang, guide)
	out.Stay = uc.stayInfo(ctx, pc, days, lang)
	return out, nil
}

// buildDetail is the trip page. guide may be nil (transport catalog unavailable): transport details are left out.
func (uc *ItineraryUseCases) buildDetail(pc *planningContext, days []entity.Day, lang string, guide *transportin.Guide) dto.TripDetailDto {
	trip := pc.trip
	rt := resolveTransport(trip.Transport, guide)
	out := dto.TripDetailDto{
		Trip:       uc.tripDto(trip, pc, lang),
		Days:       make([]dto.DayDto, 0, len(days)),
		Violations: pc.validate(days),
		Constraints: dto.ConstraintsDto{
			CheckInMin: pc.constraints.CheckInMin, CheckOutMin: pc.constraints.CheckOutMin, BufferMin: pc.constraints.BufferMin,
		},
	}
	if out.Violations == nil {
		out.Violations = []rules.Violation{}
	}
	for _, m := range pc.constraints.Meals {
		out.Constraints.Meals = append(out.Constraints.Meals, dto.MealWindowDto{Kind: m.Kind, StartMin: m.Start, EndMin: m.End})
	}

	var costItems []rules.CostItem
	var legs []rules.TravelLeg
	showsGoogle := false
	party := int64(max(trip.PartySize, 1))

	for d, day := range days {
		f := pc.frames[min(d, len(pc.frames)-1)]
		dd := dto.DayDto{
			Index: day.Index, Date: f.Date.Format("2006-01-02"), Weekday: int(f.Date.Weekday()),
			StartMin: f.Start, EndMin: f.End, Items: make([]dto.ItemDto, 0, len(day.Items)),
		}
		for i := range day.Items {
			it := &day.Items[i]
			var place *entity.PlaceFacts
			if it.PlaceID != nil {
				place = pc.places[*it.PlaceID]
			}
			cost, category, exact := rules.ItemCost(it, place, trip.BudgetLevel)
			if pc.destination.Abroad { // our prices are Vietnamese: only what the traveller entered
				cost, exact = rules.OwnCost(it)
			}
			costItems = append(costItems, rules.CostItem{Category: category, PerPerson: cost})
			item := dto.ItemDto{
				ID: it.ID, Type: string(it.Type), Kind: it.Kind, StartMin: it.StartMin, EndMin: it.EndMin,
				Title: it.Title, Note: it.Note.In(lang), NoteVi: it.Note.Vi, NoteEn: it.Note.En, Locked: it.Locked,
				CostMinVnd: it.CostMinVnd, CostMaxVnd: it.CostMaxVnd,
				Cost: dto.ItemCostDto{
					PerPerson: cost, Total: rules.PriceRange{Min: cost.Min * party, Max: cost.Max * party},
					Category: string(category), Exact: exact,
				},
			}
			// A stay item's location is the stay's Google location (in memory only): never sent to the client.
			if it.Location != nil && it.Type != entity.ItemAccommodation {
				item.Location = &dto.GeoPointDto{Lat: it.Location.Lat, Lng: it.Location.Lng}
			}
			if it.PlaceID != nil {
				item.Place = placeDto(*it.PlaceID, place)
				showsGoogle = showsGoogle || (place != nil && (place.Rating != nil || place.Location != nil))
			}
			if it.Type == entity.ItemAccommodation {
				if pc.stay != nil {
					item.NavigateURL = pc.stay.MapsURL // Google's own link to the stay
				}
			} else {
				item.NavigateURL = navigateURL(it, place)
			}
			if it.Type == entity.ItemTransport {
				item.Transport = rt.itemTransport(it.Kind)
			}
			if it.Type == entity.ItemAccommodation && pc.stay != nil {
				item.Stay = &dto.ItemStayDto{ID: pc.stay.ID, Name: pc.stay.Name, Type: pc.stay.Type, Area: pc.stay.Area}
			}

			// Leg to the next located stop of the same day.
			if i+1 < len(day.Items) {
				from := rules.ItemLocation(it, pc.places)
				to := rules.ItemLocation(&day.Items[i+1], pc.places)
				if from != nil && to != nil {
					leg := pc.travel(*from, *to)
					if leg.DistanceM >= 50 {
						legs = append(legs, leg)
						item.TravelToNext = &dto.TravelLegDto{
							Mode: string(leg.Mode), DistanceM: leg.DistanceM, Minutes: leg.Minutes,
							CostMinVnd: leg.CostMinVnd, CostMaxVnd: leg.CostMaxVnd,
						}
					}
				}
			}
			dd.Items = append(dd.Items, item)
		}
		out.Days = append(out.Days, dd)
	}

	// Local transport (E3-S2): ride-hailing and taxis are priced per leg above; rented scooters and a car with
	// driver per day, from the recommendation computed with this itinerary's distances.
	estimates := pc.recommendLocal(days)
	effective := estimateFor(estimates, pc.localMode)
	var localFixed rules.PriceRange
	if effective != nil && !perLeg(pc.localMode) {
		localFixed = rules.PriceRange{Min: effective.Total.Min, Max: effective.Total.Max}
	}
	costIn := rules.CostInput{
		PartySize: trip.PartySize, Nights: trip.Nights, Budget: trip.BudgetLevel, Items: costItems, Legs: legs,
		Intercity: rt.intercityCost(trip.PartySize), LocalFixed: localFixed, Transfers: rt.transferCost(pc.local, trip.PartySize),
	}
	if total, units, ok := stayCost(trip, pc.stay); ok {
		costIn.Accommodation, costIn.StayUnits = &total, units
	}
	if !pc.destination.Abroad {
		cost := rules.EstimateCost(costIn)
		if (rt.outbound == nil) != (rt.ret == nil) {
			cost.Notes = append(cost.Notes, "intercity_one_way")
		}
		out.Cost = &cost
	}
	out.Transport = dto.TripTransportInfoDto{
		LocalMode: pc.localMode, LocalChosen: trip.Transport.LocalMode != "" && trip.Transport.LocalMode == pc.localMode,
		Local: effective, RideApps: []transportin.Provider{}, Taxis: []transportin.Provider{},
	}
	if guide != nil {
		out.Transport.RideApps, out.Transport.Taxis = guide.RideApps, guide.Taxis
	}
	if showsGoogle {
		out.Attribution = &dto.AttributionDto{Provider: "Google Maps", Required: true}
	}
	return out
}

func (uc *ItineraryUseCases) tripDto(trip *entity.Trip, pc *planningContext, lang string) dto.TripDto {
	t := dto.TripDto{
		ID:                trip.ID,
		Destination:       destinationRef(pc, lang),
		StartDate:         trip.StartDate.Format("2006-01-02"),
		EndDate:           trip.DayDate(trip.Days - 1).Format("2006-01-02"),
		Days:              trip.Days,
		Nights:            trip.Nights,
		OriginCity:        string(trip.OriginCity),
		PartySize:         trip.PartySize,
		BudgetLevel:       string(trip.BudgetLevel),
		Pace:              string(trip.Pace),
		Interests:         nonNilStrings(trip.Interests),
		MustVisitPlaceIDs: nonNilStrings(trip.MustVisitPlaceIDs),
		ArriveTime:        rules.FormatHHMM(trip.ArriveMin),
		DepartTime:        rules.FormatHHMM(trip.DepartMin),
		Status:            string(trip.Status),
		ItineraryVersion:  trip.ItineraryVersion,
		Notices:           []dto.NoticeDto{},
		Transport:         transportChoiceDto(trip, pc.localMode),
		Stay:              stayChoiceDto(trip.Stay),
		CreatedAt:         trip.CreatedAt,
		UpdatedAt:         trip.UpdatedAt,
	}
	if trip.GeneratedSource != nil {
		s := string(*trip.GeneratedSource)
		t.GeneratedSource = &s
	}
	for _, n := range trip.Notices {
		nd := dto.NoticeDto{Code: n.Code, PlaceID: n.PlaceID}
		if p := pc.places[n.PlaceID]; p != nil {
			nd.PlaceName = p.Name
		}
		t.Notices = append(t.Notices, nd)
	}
	return t
}

func destinationRef(pc *planningContext, lang string) dto.DestinationRefDto {
	name := pc.destination.NameVi
	if lang == "en" && pc.destination.NameEn != "" {
		name = pc.destination.NameEn
	}
	return dto.DestinationRefDto{ID: pc.destination.ID, Slug: pc.destination.Slug, SlugEn: pc.destination.SlugEn, Name: name,
		Requested: pc.destination.Requested, Abroad: pc.destination.Abroad, CountryCode: pc.destination.CountryCode}
}

func placeDto(id string, p *entity.PlaceFacts) *dto.ItemPlaceDto {
	if p == nil {
		return &dto.ItemPlaceDto{ID: id, Available: false}
	}
	out := &dto.ItemPlaceDto{
		ID: p.ID, Name: p.Name, Category: p.Category, Area: p.Area, GooglePlaceID: p.GooglePlaceID,
		Rating: p.Rating, RatingCount: p.RatingCount, Available: !p.Hidden,
	}
	if p.Location != nil {
		out.Location = &dto.GeoPointDto{Lat: p.Location.Lat, Lng: p.Location.Lng}
	}
	return out
}

// navigateURL is a Google Maps directions deep link (E2-S5), by place_id when we have one.
func navigateURL(it *entity.Item, p *entity.PlaceFacts) string {
	q := url.Values{"api": {"1"}}
	switch {
	case p != nil && p.GooglePlaceID != nil:
		q.Set("destination", p.Name)
		q.Set("destination_place_id", *p.GooglePlaceID)
	case p != nil && p.Location != nil:
		q.Set("destination", fmt.Sprintf("%.6f,%.6f", p.Location.Lat, p.Location.Lng))
	case it.Location != nil:
		q.Set("destination", fmt.Sprintf("%.6f,%.6f", it.Location.Lat, it.Location.Lng))
	default:
		return ""
	}
	return "https://www.google.com/maps/dir/?" + q.Encode()
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// distanceM is the straight-line distance between two optional points.
func distanceM(a, b *entity.GeoPoint) *int {
	if a == nil || b == nil {
		return nil
	}
	d := int(geo.HaversineMeters(a.Lat, a.Lng, b.Lat, b.Lng))
	return &d
}
