package usecases

import (
	"context"
	"slices"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

const swapSuggestions = 3

// SuggestAlternatives proposes places to swap an item with (E2-S7): same type, open during the item's slot,
// not already in the trip, close to the previous stop.
func (uc *ItineraryUseCases) SuggestAlternatives(ctx context.Context, tripID string, caller Caller, itemID, lang string) (dto.SuggestionListDto, error) {
	out := dto.SuggestionListDto{Items: []dto.PlaceSuggestionDto{}}
	a, err := uc.authorize(ctx, tripID, caller, needView)
	if err != nil {
		return out, err
	}
	trip := a.trip
	current, err := uc.trips.GetItinerary(ctx, trip)
	if err != nil {
		return out, exceptions.ErrInternalServerError("Failed to load itinerary", err)
	}
	dayIdx, pos := -1, -1
	for d, day := range current.Days {
		for i, it := range day.Items {
			if it.ID == itemID {
				dayIdx, pos = d, i
			}
		}
	}
	if dayIdx < 0 {
		return out, exceptions.ErrNotFound("Item not found", nil)
	}
	item := current.Days[dayIdx].Items[pos]
	if item.Type != entity.ItemActivity && item.Type != entity.ItemMeal {
		return out, exceptions.ErrBadRequest("only activities and meals can be swapped", nil)
	}

	pc, err := uc.loadPlanningContext(ctx, trip)
	if err != nil {
		return out, err
	}
	used := placeIDs(current.Days)
	if err := uc.addPlaces(ctx, pc, used); err != nil {
		return out, err
	}

	category := entity.CategoryFood
	if item.Type == entity.ItemActivity && item.PlaceID != nil {
		if p := pc.places[*item.PlaceID]; p != nil {
			category = p.Category
		}
	}
	// Distance is measured from the previous located stop, else from the item's own place.
	var anchor *entity.GeoPoint
	for i := pos - 1; i >= 0 && anchor == nil; i-- {
		anchor = rules.ItemLocation(&current.Days[dayIdx].Items[i], pc.places)
	}
	if anchor == nil {
		anchor = rules.ItemLocation(&item, pc.places)
	}
	date := pc.frames[dayIdx].Date

	type scored struct {
		p     *entity.PlaceFacts
		score float64
		dist  *int
	}
	var candidates []scored
	for _, p := range pc.visible {
		if p.Category != category || !p.Eligible || slices.Contains(used, p.ID) {
			continue
		}
		if !rules.IsOpenFor(p.Hours, date, item.StartMin, item.EndMin) {
			continue
		}
		s := scored{p: p, score: p.Score * rules.InterestFit(p, trip.Interests)}
		if d := distanceM(anchor, p.Location); d != nil {
			s.dist = d
			s.score -= 0.3 * float64(*d) / 1000
		}
		candidates = append(candidates, s)
	}
	slices.SortStableFunc(candidates, func(a, b scored) int {
		switch {
		case a.score > b.score:
			return -1
		case a.score < b.score:
			return 1
		}
		return 0
	})
	l := normLang(lang)
	for _, c := range candidates[:min(swapSuggestions, len(candidates))] {
		out.Items = append(out.Items, dto.PlaceSuggestionDto{
			ID: c.p.ID, Name: c.p.Name, Category: c.p.Category, Area: c.p.Area, Rating: c.p.Rating,
			RatingCount: c.p.RatingCount, DistanceM: c.dist, Note: rules.PlaceNote(c.p).In(l),
		})
		if c.p.Rating != nil {
			out.Attribution = &dto.AttributionDto{Provider: "Google Maps", Required: true}
		}
	}
	return out, nil
}
