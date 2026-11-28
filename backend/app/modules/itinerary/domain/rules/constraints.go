// Package rules holds the pure itinerary logic of Epic 2: constraints, scheduling, validation, the heuristic
// planner and cost estimates. No I/O; everything here is unit-tested.
package rules

import (
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
)

const (
	MinutesPerDay = 24 * 60

	ArriveBlockMin   = 30 // default "arrive and freshen up" block on day 1 (Epic 3 sets the real transfer time)
	DepartBlockMin   = 30 // default "head to the station" block on the last day (transfer + boarding with Epic 3)
	CheckInBlockMin  = 30
	CheckOutBlockMin = 15

	DefaultArriveMin = 7 * 60  // sleeper bus / early flight, until the traveller picks their transport (Epic 3)
	DefaultDepartMin = 18 * 60 // evening departure
)

// MealWindow is when a meal may happen and how long it takes.
type MealWindow struct {
	Kind     string
	Start    int
	End      int
	Duration int
}

// PaceProfile shapes a day: its usual window, how many activities fit and the longest acceptable span.
type PaceProfile struct {
	DayStart         int
	DayEnd           int
	ActivitiesPerDay int
	MaxSpanMin       int
}

// Constraints are the hard rules every itinerary must respect (E2-S4).
type Constraints struct {
	Meals       []MealWindow
	CheckInMin  int // earliest check-in
	CheckOutMin int // latest check-out
	BufferMin   int // slack added to travel time between two stops
	Pace        PaceProfile
}

// DefaultMealWindows: breakfast 6:30–9:00, lunch 11:00–13:30, dinner 17:30–20:30.
var DefaultMealWindows = []MealWindow{
	{Kind: entity.KindBreakfast, Start: 6*60 + 30, End: 9 * 60, Duration: 45},
	{Kind: entity.KindLunch, Start: 11 * 60, End: 13*60 + 30, Duration: 60},
	{Kind: entity.KindDinner, Start: 17*60 + 30, End: 20*60 + 30, Duration: 75},
}

func PaceProfileFor(p entity.Pace) PaceProfile {
	switch p {
	case entity.PaceRelaxed:
		return PaceProfile{DayStart: 8 * 60, DayEnd: 20*60 + 30, ActivitiesPerDay: 3, MaxSpanMin: 13 * 60}
	case entity.PacePacked:
		return PaceProfile{DayStart: 6*60 + 30, DayEnd: 22 * 60, ActivitiesPerDay: 6, MaxSpanMin: 16 * 60}
	default:
		return PaceProfile{DayStart: 7*60 + 30, DayEnd: 21 * 60, ActivitiesPerDay: 4, MaxSpanMin: 14*60 + 30}
	}
}

func DefaultConstraints(p entity.Pace) Constraints {
	return Constraints{
		Meals:       DefaultMealWindows,
		CheckInMin:  14 * 60,
		CheckOutMin: 12 * 60,
		BufferMin:   15,
		Pace:        PaceProfileFor(p),
	}
}

func (c Constraints) Meal(kind string) (MealWindow, bool) {
	for _, m := range c.Meals {
		if m.Kind == kind {
			return m, true
		}
	}
	return MealWindow{}, false
}

// DayFrame is the usable window of one trip day and the fixed events it must contain.
type DayFrame struct {
	Index    int
	Date     time.Time
	Start    int // first minute the group is available
	End      int // last minute (departure on the last day)
	Arrive   bool
	Depart   bool
	CheckIn  bool
	CheckOut bool
	// ArriveBlock / DepartBlock: length of the arrival item (transfer to town) and of the departure item
	// (transfer + boarding before the scheduled departure at End).
	ArriveBlock int
	DepartBlock int
}

// ActivityEnd is the latest minute an activity may end (before the departure block).
func (f DayFrame) ActivityEnd() int {
	if f.Depart {
		return f.End - f.DepartBlock
	}
	return f.End
}

// BuildFrames derives every day's window from the trip: day 1 starts at arrival, the last day ends at departure,
// the others follow the pace. Check-in is on day 1 and check-out on the last day when the trip has nights.
func BuildFrames(trip *entity.Trip, c Constraints) []DayFrame {
	frames := make([]DayFrame, trip.Days)
	arriveBlock, departBlock := blockOr(trip.ArriveBlockMin, ArriveBlockMin), blockOr(trip.DepartBlockMin, DepartBlockMin)
	for i := range frames {
		f := DayFrame{Index: i, Date: trip.DayDate(i), Start: c.Pace.DayStart, End: c.Pace.DayEnd,
			ArriveBlock: arriveBlock, DepartBlock: departBlock}
		if i == 0 {
			f.Arrive = true
			f.Start = trip.ArriveMin
			f.CheckIn = trip.Nights > 0
		}
		if i == trip.Days-1 {
			f.Depart = true
			f.End = trip.DepartMin
			f.CheckOut = trip.Nights > 0
		}
		// A departure earlier than the pace start (or an arrival after the pace end) still gets a usable frame.
		if f.End <= f.Start {
			f.End = min(f.Start+f.DepartBlock, MinutesPerDay-1)
		}
		frames[i] = f
	}
	return frames
}

func blockOr(v, fallback int) int {
	if v > 0 {
		return v
	}
	return fallback
}

// MealRequired reports whether a day frame should contain the meal: the frame covers the window
// with room for the meal itself.
func MealRequired(m MealWindow, f DayFrame) bool {
	start := f.Start
	if f.Arrive {
		start += f.ArriveBlock
	}
	end := f.ActivityEnd()
	return max(start, m.Start)+m.Duration <= min(end, m.End)
}

// DefaultDuration is the visit length used when a place has none.
func DefaultDuration(category string) int {
	switch category {
	case entity.CategoryNature:
		return 90
	case entity.CategoryNightlife:
		return 90
	case entity.CategoryFood:
		return 60
	default:
		return 60
	}
}
