package usecases

import (
	"context"

	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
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
	pc := newContext(trip, dest)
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
	pc := newContext(trip, dest)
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

func newContext(trip *entity.Trip, dest discoveryin.PlanningDestination) *planningContext {
	c := rules.DefaultConstraints(trip.Pace)
	return &planningContext{
		trip:        trip,
		destination: dest,
		places:      map[string]*entity.PlaceFacts{},
		constraints: c,
		frames:      rules.BuildFrames(trip, c),
		travel:      rules.EstimateTravel(trip.PartySize),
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
