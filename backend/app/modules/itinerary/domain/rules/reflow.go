package rules

import "github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"

// Reflow re-times a day after the traveller reordered or inserted items: items keep their order and duration and
// follow each other with travel time + buffer, starting when the day started before (its earliest item).
// Locked items and the arrival/departure never move; meals and check-in are only pushed later, never pulled out of
// their window. When the flow runs into a fixed item, the overlap is left for the validator to report.
func Reflow(items []entity.Item, places map[string]*entity.PlaceFacts, c Constraints, travel TravelFunc) []entity.Item {
	out := make([]entity.Item, len(items))
	copy(out, items)
	if len(out) == 0 {
		return out
	}
	t := out[0].StartMin
	for _, it := range out {
		t = min(t, it.StartMin)
	}
	var prevLoc *entity.GeoPoint
	for i := range out {
		it := &out[i]
		loc := ItemLocation(it, places)
		fixed := it.Locked || it.Type == entity.ItemTransport
		if !fixed {
			start := t
			if i > 0 {
				gap, _ := gapNeeded(travel, prevLoc, loc, c.BufferMin)
				start += gap
			}
			if it.Type == entity.ItemMeal || (it.Type == entity.ItemAccommodation && it.Kind == entity.KindCheckIn) {
				start = max(start, it.StartMin)
			}
			dur := max(it.DurationMin(), 1)
			it.StartMin = min(start, MinutesPerDay-1)
			it.EndMin = min(it.StartMin+dur, MinutesPerDay)
		}
		t = max(t, it.EndMin)
		prevLoc = loc
	}
	return out
}
