package usecases

import (
	"context"

	stayin "github.com/longtk26/travel-planning/backend/app/modules/accommodation/ports/in"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	transportin "github.com/longtk26/travel-planning/backend/app/modules/transport/ports/in"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// planningContext is everything the planner, scheduler and validator need for one trip.
type planningContext struct {
	trip        *entity.Trip
	destination discoveryin.PlanningDestination
	places      map[string]*entity.PlaceFacts // visible places of the destination + referenced hidden ones
	visible     []*entity.PlaceFacts
	constraints rules.Constraints
	frames      []rules.DayFrame
	travel      rules.TravelFunc
	local       transportin.ILocalModel // nil abroad, or when the transport catalog failed: built-in estimate
	localMode   string                  // the trip's local mode, or the default (ride-hailing, else taxi)
	stay        *stayin.Stay            // the chosen stay (Epic 4), nil when none or no longer available
}

// loadPlanningContext reads the destination's whole catalog (generation and swaps).
func (uc *ItineraryUseCases) loadPlanningContext(ctx context.Context, trip *entity.Trip) (*planningContext, error) {
	dest, err := uc.destination(ctx, trip.DestinationID)
	if err != nil {
		return nil, err
	}
	list, err := uc.catalog.ListPlanningPlaces(ctx, dest.ID)
	if err != nil {
		return nil, exceptions.ErrInternalServerError("Failed to load places", err)
	}
	pc := newContext(trip, dest, uc.localModel(ctx, dest))
	pc.stay = uc.chosenStay(ctx, trip, "vi")
	for i := range list {
		f := toFacts(&list[i])
		pc.places[f.ID] = f
		pc.visible = append(pc.visible, f)
	}
	return pc, nil
}

// loadReferencedContext reads only the given places (the trip page), hidden ones included.
func (uc *ItineraryUseCases) loadReferencedContext(ctx context.Context, trip *entity.Trip, placeIDs []string) (*planningContext, error) {
	dest, err := uc.destination(ctx, trip.DestinationID)
	if err != nil {
		return nil, err
	}
	pc := newContext(trip, dest, uc.localModel(ctx, dest))
	pc.stay = uc.chosenStay(ctx, trip, "vi")
	if err := uc.addPlaces(ctx, pc, placeIDs); err != nil {
		return nil, err
	}
	return pc, nil
}

// addPlaces loads places missing from the context (e.g. hidden since they were added to the trip).
func (uc *ItineraryUseCases) addPlaces(ctx context.Context, pc *planningContext, ids []string) error {
	var missing []string
	for _, id := range ids {
		if _, ok := pc.places[id]; !ok {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	found, err := uc.catalog.GetPlanningPlaces(ctx, missing)
	if err != nil {
		return exceptions.ErrInternalServerError("Failed to load places", err)
	}
	for id := range found {
		p := found[id]
		f := toFacts(&p)
		if p.DestinationID != pc.destination.ID {
			f.Hidden = true // never plan with another destination's place
		}
		pc.places[id] = f
	}
	return nil
}

// localModel loads the destination's local transport prices; a failure only degrades estimates, so it is logged.
// Abroad there are none (the catalog falls back to Vietnamese prices and apps).
func (uc *ItineraryUseCases) localModel(ctx context.Context, dest discoveryin.PlanningDestination) transportin.ILocalModel {
	if uc.transport == nil || dest.Abroad {
		return nil
	}
	m, err := uc.transport.Local(ctx, dest.ID)
	if err != nil {
		uc.logger.Warn().Err(err).Str("destination", dest.ID).Msg("transport catalog unavailable: default travel estimates")
		return nil
	}
	return m
}

func newContext(trip *entity.Trip, dest discoveryin.PlanningDestination, local transportin.ILocalModel) *planningContext {
	c := rules.DefaultConstraints(trip.Pace)
	pc := &planningContext{
		trip:        trip,
		destination: dest,
		places:      map[string]*entity.PlaceFacts{},
		constraints: c,
		frames:      rules.BuildFrames(trip, c),
		travel:      rules.EstimateTravel(trip.PartySize),
		local:       local,
	}
	if local != nil {
		pc.localMode = effectiveLocalMode(trip, local)
		pc.travel = rules.NewTravel(legPricer(local, pc.localMode, trip.PartySize))
	}
	if dest.Abroad {
		pc.travel = rules.TravelAbroad()
	}
	return pc
}

const (
	localRideHailing = "ride_hailing"
	localTaxi        = "taxi"
)

// effectiveLocalMode is the traveller's choice when it is available here, else ride-hailing (the plan's default
// before a choice), else taxi where no ride-hailing app operates.
func effectiveLocalMode(trip *entity.Trip, local transportin.ILocalModel) string {
	for _, mode := range []string{trip.Transport.LocalMode, localRideHailing, localTaxi} {
		if mode == "" {
			continue
		}
		if _, _, ok := local.LegCost(mode, trip.PartySize, 1000); ok {
			return mode
		}
	}
	return localTaxi
}

// perLeg reports whether a local mode is paid per ride (otherwise per day: rented scooter, car with driver).
func perLeg(mode string) bool { return mode == localRideHailing || mode == localTaxi }

// legPricer prices legs with the transport catalog: rides pay a fare and wait for pickup, rented vehicles are free
// per leg (their cost is per day) and leave at once.
func legPricer(local transportin.ILocalModel, mode string, partySize int) rules.LegPricer {
	return func(meters int) (rules.TravelMode, int, int64, int64) {
		vehicle, cost, _ := local.LegCost(mode, partySize, meters)
		travelMode := rules.ModeCar
		if vehicle == "bike" || vehicle == "motorbike" {
			travelMode = rules.ModeMotorbike
		}
		wait := 0
		if perLeg(mode) {
			wait = 5
		}
		return travelMode, wait, cost.Min, cost.Max
	}
}

func toFacts(p *discoveryin.PlanningPlace) *entity.PlaceFacts {
	f := &entity.PlaceFacts{
		ID:             p.ID,
		GooglePlaceID:  p.GooglePlaceID,
		Name:           p.Name,
		Category:       p.Category,
		Tags:           p.Tags,
		DurationMin:    rules.DefaultDuration(p.Category),
		TicketPriceVnd: p.TicketPriceVnd,
		AvgSpendVnd:    p.AvgSpendVnd,
		EditorialNote:  entity.LocalizedText{Vi: p.EditorialNoteVi, En: p.EditorialNoteEn},
		Score:          p.Score,
		Eligible:       p.Eligible,
		Hidden:         p.Hidden,
		PriceLevel:     p.PriceLevel,
		Rating:         p.Rating,
		RatingCount:    p.UserRatingCount,
	}
	if p.SuggestedDurationMin != nil && *p.SuggestedDurationMin > 0 {
		f.DurationMin = *p.SuggestedDurationMin
	}
	if p.BestTimeOfDay != nil {
		f.BestTimeOfDay = *p.BestTimeOfDay
	}
	if p.Area != nil {
		f.Area = *p.Area
	}
	if p.Location != nil {
		f.Location = &entity.GeoPoint{Lat: p.Location.Lat, Lng: p.Location.Lng}
	}
	if p.OpeningHours != nil {
		f.Hours = make([]entity.WeeklyInterval, 0, len(p.OpeningHours))
		for _, iv := range p.OpeningHours {
			f.Hours = append(f.Hours, entity.WeeklyInterval{Open: iv.Open, Close: iv.Close})
		}
	}
	return f
}

func (pc *planningContext) validate(days []entity.Day) []rules.Violation {
	return rules.Validate(rules.ValidationInput{
		Frames: pc.frames, Days: days, Places: pc.places, Constraints: pc.constraints, Travel: pc.travel,
	})
}

// placeIDs lists the places an itinerary references.
func placeIDs(days []entity.Day) []string {
	seen := map[string]bool{}
	var out []string
	for _, d := range days {
		for _, it := range d.Items {
			if it.PlaceID != nil && !seen[*it.PlaceID] {
				seen[*it.PlaceID] = true
				out = append(out, *it.PlaceID)
			}
		}
	}
	return out
}
