package rules

import (
	"slices"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
)

// FitTransportItems re-times a day after the trip's arrival or departure changed (Epic 3): the arrival item moves
// to the new arrival and its transfer length, the departure item ends at the new departure. When the new arrival
// lands on later items, they flow after it (Reflow keeps their order and duration). A departure moved earlier
// is not repaired here; the validator reports items after it and the traveller can regenerate the day.
func FitTransportItems(items []entity.Item, f DayFrame, places map[string]*entity.PlaceFacts, c Constraints, travel TravelFunc, newID func() string) []entity.Item {
	out := slices.Clone(items)
	isKind := func(kind string) func(entity.Item) bool {
		return func(it entity.Item) bool { return it.Type == entity.ItemTransport && it.Kind == kind }
	}
	if f.Arrive {
		var arrive entity.Item
		if i := slices.IndexFunc(out, isKind(entity.KindArrive)); i >= 0 {
			arrive = out[i]
			out = slices.Delete(out, i, i+1)
		} else {
			arrive = entity.Item{ID: newID(), Type: entity.ItemTransport, Kind: entity.KindArrive}
		}
		arrive.StartMin, arrive.EndMin = f.Start, min(f.Start+f.ArriveBlock, MinutesPerDay)
		out = slices.Insert(out, 0, arrive)
		if slices.ContainsFunc(out[1:], func(it entity.Item) bool { return it.StartMin < arrive.EndMin }) {
			out = Reflow(out, places, c, travel)
		}
	}
	if f.Depart {
		var depart entity.Item
		if i := slices.IndexFunc(out, isKind(entity.KindDepart)); i >= 0 {
			depart = out[i]
			out = slices.Delete(out, i, i+1)
		} else {
			depart = entity.Item{ID: newID(), Type: entity.ItemTransport, Kind: entity.KindDepart}
		}
		depart.StartMin, depart.EndMin = max(f.End-f.DepartBlock, 0), f.End
		out = append(out, depart)
	}
	slices.SortStableFunc(out, func(a, b entity.Item) int { return a.StartMin - b.StartMin })
	return out
}
