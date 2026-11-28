package rules

import (
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
)

func codes(vs []Violation) map[string]int {
	out := map[string]int{}
	for _, v := range vs {
		out[v.Code]++
	}
	return out
}

func middleFrame(date ...int) DayFrame {
	c := DefaultConstraints(entity.PaceBalanced)
	return DayFrame{Index: 0, Date: monday, Start: c.Pace.DayStart, End: c.Pace.DayEnd, ArriveBlock: ArriveBlockMin, DepartBlock: DepartBlockMin}
}

func validateDay(t *testing.T, f DayFrame, places map[string]*entity.PlaceFacts, items ...entity.Item) []Violation {
	t.Helper()
	return Validate(ValidationInput{
		Frames: []DayFrame{f}, Days: []entity.Day{{Index: 0, Items: items}}, Places: places,
		Constraints: DefaultConstraints(entity.PaceBalanced), Travel: EstimateTravel(4),
	})
}

func activity(id, placeID string, start, end int) entity.Item {
	return entity.Item{ID: id, Type: entity.ItemActivity, PlaceID: strPtr(placeID), StartMin: start, EndMin: end}
}

func TestValidateClosedOnMonday(t *testing.T) {
	museum := place("museum", entity.CategoryAttraction, near(0, 0), closedOn(daily(hhmm(8, 0), hhmm(17, 0)), 1), 4.5)
	vs := validateDay(t, middleFrame(), placeMap(museum), activity("a", "museum", hhmm(9, 0), hhmm(10, 0)))
	if codes(vs)[VPlaceClosed] != 1 {
		t.Fatalf("want place_closed on Monday, got %+v", vs)
	}

	f := middleFrame()
	f.Date = saturday
	vs = validateDay(t, f, placeMap(museum), activity("a", "museum", hhmm(9, 0), hhmm(10, 0)))
	if codes(vs)[VPlaceClosed] != 0 {
		t.Fatalf("open on Saturday, got %+v", vs)
	}
}

func TestValidateBlockMustFitOpeningHours(t *testing.T) {
	cafe := place("cafe", entity.CategoryCafe, near(0, 0), daily(hhmm(7, 0), hhmm(10, 0)), 4.2)
	vs := validateDay(t, middleFrame(), placeMap(cafe), activity("a", "cafe", hhmm(9, 30), hhmm(10, 30)))
	if codes(vs)[VPlaceClosed] != 1 {
		t.Fatalf("closing at 10:00 during a 9:30–10:30 visit must be flagged, got %+v", vs)
	}
}

func TestValidateUnknownHoursCountAsOpen(t *testing.T) {
	lake := place("lake", entity.CategoryNature, near(0, 0), nil, 4.5)
	vs := validateDay(t, middleFrame(), placeMap(lake), activity("a", "lake", hhmm(5, 0), hhmm(6, 0)))
	if codes(vs)[VPlaceClosed] != 0 {
		t.Fatalf("unknown hours must not be flagged, got %+v", vs)
	}
}

func TestValidateTwoHourTravel(t *testing.T) {
	a := place("a", entity.CategoryAttraction, near(0, 0), nil, 4.5)
	far := place("far", entity.CategoryNature, near(45, 0), nil, 4.5) // ~60 km by road: > 2 hours by car
	vs := validateDay(t, middleFrame(), placeMap(a, far),
		activity("1", "a", hhmm(9, 0), hhmm(10, 0)),
		activity("2", "far", hhmm(10, 30), hhmm(12, 0)),
	)
	var tight *Violation
	for i := range vs {
		if vs[i].Code == VTravelTooTight {
			tight = &vs[i]
		}
	}
	if tight == nil || tight.ItemID != "2" || tight.Params["needed_min"] < 120 {
		t.Fatalf("want travel_too_tight needing ≥ 120 min on item 2, got %+v", vs)
	}
}

func TestValidateBufferBetweenNearbyStops(t *testing.T) {
	a := place("a", entity.CategoryAttraction, near(0, 0), nil, 4.5)
	b := place("b", entity.CategoryAttraction, near(2, 0), nil, 4.5)
	vs := validateDay(t, middleFrame(), placeMap(a, b),
		activity("1", "a", hhmm(9, 0), hhmm(10, 0)),
		activity("2", "b", hhmm(10, 5), hhmm(11, 0)),
	)
	if codes(vs)[VTravelTooTight] != 1 {
		t.Fatalf("5 minutes for a 2.7 km ride + 15 min buffer must be flagged, got %+v", vs)
	}
}

func TestValidateOverlapAndInvalidTime(t *testing.T) {
	a := place("a", entity.CategoryAttraction, near(0, 0), nil, 4.5)
	vs := validateDay(t, middleFrame(), placeMap(a),
		activity("1", "a", hhmm(9, 0), hhmm(10, 0)),
		entity.Item{ID: "2", Type: entity.ItemCustom, Title: "Nap", StartMin: hhmm(9, 30), EndMin: hhmm(10, 30)},
		entity.Item{ID: "3", Type: entity.ItemCustom, Title: "Broken", StartMin: hhmm(12, 0), EndMin: hhmm(11, 0)},
	)
	c := codes(vs)
	if c[VOverlap] != 1 || c[VInvalidTime] != 1 {
		t.Fatalf("want overlap and invalid_time, got %+v", vs)
	}
}

func TestValidateMeals(t *testing.T) {
	vs := validateDay(t, middleFrame(), nil,
		entity.Item{ID: "b", Type: entity.ItemMeal, Kind: entity.KindBreakfast, StartMin: hhmm(7, 30), EndMin: hhmm(8, 15)},
		entity.Item{ID: "l", Type: entity.ItemMeal, Kind: entity.KindLunch, StartMin: hhmm(14, 0), EndMin: hhmm(15, 0)},
	)
	c := codes(vs)
	if c[VMealOutsideWindow] != 1 {
		t.Fatalf("lunch at 14:00 is outside 11:00–13:30, got %+v", vs)
	}
	if c[VMealMissing] != 1 {
		t.Fatalf("dinner is missing on a full day, got %+v", vs)
	}
	for _, v := range vs {
		if v.Code == VMealMissing && v.Kind != entity.KindDinner {
			t.Fatalf("missing meal should be dinner, got %+v", v)
		}
	}
}

func TestValidateCheckInOutAndDepartures(t *testing.T) {
	tr := trip(2, 1, saturday, entity.PaceBalanced)
	c := DefaultConstraints(tr.Pace)
	frames := BuildFrames(tr, c)
	days := []entity.Day{
		{Index: 0, Items: []entity.Item{
			{ID: "arr", Type: entity.ItemTransport, Kind: entity.KindArrive, StartMin: hhmm(7, 0), EndMin: hhmm(7, 30)},
			{ID: "early", Type: entity.ItemCustom, StartMin: hhmm(6, 0), EndMin: hhmm(6, 30)},
			{ID: "ci", Type: entity.ItemAccommodation, Kind: entity.KindCheckIn, StartMin: hhmm(12, 0), EndMin: hhmm(12, 30)},
		}},
		{Index: 1, Items: []entity.Item{
			{ID: "co", Type: entity.ItemAccommodation, Kind: entity.KindCheckOut, StartMin: hhmm(12, 30), EndMin: hhmm(12, 45)},
			{ID: "late", Type: entity.ItemCustom, StartMin: hhmm(17, 45), EndMin: hhmm(18, 30)},
		}},
	}
	vs := Validate(ValidationInput{Frames: frames, Days: days, Constraints: c, Travel: EstimateTravel(4)})
	got := codes(vs)
	for _, code := range []string{VCheckInTooEarly, VCheckOutTooLate, VBeforeArrival, VAfterDeparture} {
		if got[code] != 1 {
			t.Errorf("want %s, got %+v", code, vs)
		}
	}
}

func TestValidateDayTooLong(t *testing.T) {
	tr := trip(3, 2, saturday, entity.PaceRelaxed)
	c := DefaultConstraints(tr.Pace)
	frames := BuildFrames(tr, c)
	days := []entity.Day{{}, {Index: 1, Items: []entity.Item{
		{ID: "1", Type: entity.ItemCustom, StartMin: hhmm(6, 0), EndMin: hhmm(7, 0)},
		{ID: "2", Type: entity.ItemCustom, StartMin: hhmm(20, 0), EndMin: hhmm(20, 30)},
	}}}
	vs := Validate(ValidationInput{Frames: frames, Days: days, Constraints: c, Travel: EstimateTravel(4)})
	if codes(vs)[VDayTooLong] != 1 {
		t.Fatalf("a 14.5 h span exceeds the relaxed limit, got %+v", vs)
	}
}
