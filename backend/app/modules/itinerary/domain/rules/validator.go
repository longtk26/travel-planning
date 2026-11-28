package rules

import (
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
)

type Severity string

const (
	// SeverityError breaks a hard constraint: generation never returns such a plan. A traveller may still keep it.
	SeverityError Severity = "error"
	// SeverityWarning is advisory (a missing meal, a place whose data is gone).
	SeverityWarning Severity = "warning"
)

// Violation codes; the UI translates them, Params fill the message.
const (
	VInvalidTime       = "invalid_time"
	VOverlap           = "overlap"
	VPlaceClosed       = "place_closed"
	VPlaceUnavailable  = "place_unavailable"
	VTravelTooTight    = "travel_too_tight"
	VMealOutsideWindow = "meal_outside_window"
	VMealMissing       = "meal_missing"
	VDayTooLong        = "day_too_long"
	VBeforeArrival     = "before_arrival"
	VAfterDeparture    = "after_departure"
	VCheckInTooEarly   = "check_in_too_early"
	VCheckOutTooLate   = "check_out_too_late"
	VCheckInMissing    = "check_in_missing"
)

type Violation struct {
	Code     string         `json:"code"`
	Severity Severity       `json:"severity"`
	DayIndex int            `json:"day_index"`
	ItemID   string         `json:"item_id,omitempty"`
	Kind     string         `json:"kind,omitempty"` // meal kind for meal violations
	Params   map[string]int `json:"params,omitempty"`
}

type ValidationInput struct {
	Frames      []DayFrame
	Days        []entity.Day
	Places      map[string]*entity.PlaceFacts
	Constraints Constraints
	Travel      TravelFunc
}

// HasErrors reports whether any violation breaks a hard constraint.
func HasErrors(vs []Violation) bool {
	for _, v := range vs {
		if v.Severity == SeverityError {
			return true
		}
	}
	return false
}

// ItemLocation is the place's live location, or the traveller's pin for a custom item.
func ItemLocation(it *entity.Item, places map[string]*entity.PlaceFacts) *entity.GeoPoint {
	if it.PlaceID != nil {
		if p := places[*it.PlaceID]; p != nil {
			return p.Location
		}
		return nil
	}
	return it.Location
}

// Validate checks an itinerary against the hard constraints of E2-S4. Items of a day must be in display order.
func Validate(in ValidationInput) []Violation {
	var out []Violation
	add := func(code string, sev Severity, day int, itemID string, params map[string]int) {
		out = append(out, Violation{Code: code, Severity: sev, DayIndex: day, ItemID: itemID, Params: params})
	}
	c := in.Constraints

	for d, day := range in.Days {
		if d >= len(in.Frames) {
			break
		}
		f := in.Frames[d]
		mealsSeen := map[string]bool{}
		checkInSeen := false
		var prev *entity.Item
		var prevLoc *entity.GeoPoint
		spanStart, spanEnd := -1, -1

		for i := range day.Items {
			it := &day.Items[i]
			if it.StartMin < 0 || it.EndMin > MinutesPerDay || it.EndMin <= it.StartMin {
				add(VInvalidTime, SeverityError, d, it.ID, nil)
				continue
			}
			isArrive := it.Type == entity.ItemTransport && it.Kind == entity.KindArrive
			isDepart := it.Type == entity.ItemTransport && it.Kind == entity.KindDepart

			if prev != nil && it.StartMin < prev.EndMin {
				add(VOverlap, SeverityError, d, it.ID, map[string]int{"overlap_min": prev.EndMin - it.StartMin})
			}

			var place *entity.PlaceFacts
			if it.PlaceID != nil {
				place = in.Places[*it.PlaceID]
				if place == nil || place.Hidden {
					add(VPlaceUnavailable, SeverityWarning, d, it.ID, nil)
					place = nil
				} else if !IsOpenFor(place.Hours, f.Date, it.StartMin, it.EndMin) {
					add(VPlaceClosed, SeverityError, d, it.ID, nil)
				}
			}

			loc := ItemLocation(it, in.Places)
			if prev != nil && it.StartMin >= prev.EndMin {
				if need, _ := gapNeeded(in.Travel, prevLoc, loc, c.BufferMin); need > 0 && it.StartMin-prev.EndMin < need {
					add(VTravelTooTight, SeverityError, d, it.ID,
						map[string]int{"needed_min": need, "gap_min": it.StartMin - prev.EndMin})
				}
			}

			if it.Type == entity.ItemMeal {
				mealsSeen[it.Kind] = true
				if m, ok := c.Meal(it.Kind); ok && (it.StartMin < m.Start || it.EndMin > m.End) {
					add(VMealOutsideWindow, SeverityError, d, it.ID, map[string]int{"window_start": m.Start, "window_end": m.End})
					out[len(out)-1].Kind = it.Kind
				}
			}
			if it.Type == entity.ItemAccommodation {
				switch it.Kind {
				case entity.KindCheckIn:
					checkInSeen = true
					if it.StartMin < c.CheckInMin {
						add(VCheckInTooEarly, SeverityError, d, it.ID, map[string]int{"check_in_min": c.CheckInMin})
					}
				case entity.KindCheckOut:
					if it.EndMin > c.CheckOutMin {
						add(VCheckOutTooLate, SeverityError, d, it.ID, map[string]int{"check_out_min": c.CheckOutMin})
					}
				}
			}

			if f.Arrive && !isArrive && it.StartMin < f.Start {
				add(VBeforeArrival, SeverityError, d, it.ID, map[string]int{"arrive_min": f.Start})
			}
			if f.Depart && !isDepart && it.EndMin > f.ActivityEnd() {
				add(VAfterDeparture, SeverityError, d, it.ID, map[string]int{"depart_min": f.End})
			}

			if !isArrive && !isDepart {
				if spanStart < 0 {
					spanStart = it.StartMin
				}
				spanEnd = max(spanEnd, it.EndMin)
			}
			prev = it
			// A stop without a known location (check-in at a stay not chosen yet) breaks the travel chain.
			prevLoc = loc
		}

		if spanStart >= 0 && spanEnd-spanStart > c.Pace.MaxSpanMin {
			add(VDayTooLong, SeverityError, d, "", map[string]int{"span_min": spanEnd - spanStart, "max_min": c.Pace.MaxSpanMin})
		}
		for _, m := range c.Meals {
			if !mealsSeen[m.Kind] && MealRequired(m, f) {
				add(VMealMissing, SeverityWarning, d, "", map[string]int{"window_start": m.Start, "window_end": m.End})
				out[len(out)-1].Kind = m.Kind
			}
		}
		if f.CheckIn && !checkInSeen {
			add(VCheckInMissing, SeverityWarning, d, "", nil)
		}
	}
	return out
}
