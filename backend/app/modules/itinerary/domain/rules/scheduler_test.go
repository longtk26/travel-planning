package rules

import (
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
)

// dalatFixture: sights around the centre, food places for meals, a bar that opens at 18:00 and a museum closed on Mondays.
func dalatFixture() map[string]*entity.PlaceFacts {
	return placeMap(
		place("lake", entity.CategoryNature, near(0, 0), nil, 4.6),
		place("pagoda", entity.CategoryAttraction, near(-2, -4), daily(hhmm(7, 0), hhmm(17, 0)), 4.7),
		place("museum", entity.CategoryAttraction, near(1, -1), closedOn(daily(hhmm(8, 0), hhmm(17, 0)), 1), 4.4),
		place("view", entity.CategoryViewpoint, near(3, 2), daily(hhmm(6, 0), hhmm(18, 0)), 4.5),
		place("cafe", entity.CategoryCafe, near(0.5, 0.5), daily(hhmm(7, 0), hhmm(22, 0)), 4.3),
		place("market", entity.CategoryMarket, near(-0.4, 0.2), daily(hhmm(6, 0), hhmm(23, 0)), 4.5),
		place("bar", entity.CategoryNightlife, near(0.3, 0), daily(hhmm(18, 0), hhmm(23, 59)), 4.8),
		place("pho", entity.CategoryFood, near(0.2, 0.1), daily(hhmm(6, 0), hhmm(11, 0)), 4.4),
		place("com", entity.CategoryFood, near(-0.3, 0.3), daily(hhmm(10, 0), hhmm(21, 0)), 4.5),
		place("lau", entity.CategoryFood, near(0.1, -0.3), daily(hhmm(16, 0), hhmm(22, 0)), 4.3),
		place("banhcan", entity.CategoryFood, near(0.4, 0.4), daily(hhmm(6, 0), hhmm(22, 0)), 4.2),
	)
}

var mealPool = []string{"com", "pho", "lau", "banhcan"}

func schedule(t *testing.T, f DayFrame, places map[string]*entity.PlaceFacts, day ProposedDay, fixed ...entity.Item) ([]entity.Item, []Dropped) {
	t.Helper()
	c := DefaultConstraints(entity.PaceBalanced)
	items, dropped := ScheduleDay(ScheduleInput{
		Frame: f, Day: day, Fixed: fixed, MealPool: mealPool, Places: places, Used: map[string]bool{},
		Constraints: c, Travel: EstimateTravel(4), NewID: idGen(),
	})
	vs := Validate(ValidationInput{
		Frames: []DayFrame{f}, Days: []entity.Day{{Index: f.Index, Items: items}}, Places: places,
		Constraints: c, Travel: EstimateTravel(4),
	})
	if HasErrors(vs) {
		t.Fatalf("scheduler output must pass the validator, got %+v\nitems: %+v", vs, items)
	}
	return items, dropped
}

func stops(ids ...string) ProposedDay {
	d := ProposedDay{}
	for _, id := range ids {
		d.Stops = append(d.Stops, ProposedStop{PlaceID: id})
	}
	return d
}

func kinds(items []entity.Item) map[string]int {
	out := map[string]int{}
	for _, it := range items {
		if it.Kind != "" {
			out[it.Kind]++
		}
	}
	return out
}

func TestScheduleFullDayHasThreeMealsAndKeepsOrder(t *testing.T) {
	items, dropped := schedule(t, middleFrame(), dalatFixture(), stops("pagoda", "lake", "view", "cafe", "market"))
	k := kinds(items)
	if k[entity.KindBreakfast] != 1 || k[entity.KindLunch] != 1 || k[entity.KindDinner] != 1 {
		t.Fatalf("want 3 meals, got %v: %+v", k, items)
	}
	var order []string
	for _, it := range items {
		if it.Type == entity.ItemActivity {
			order = append(order, *it.PlaceID)
		}
	}
	if len(order) < 4 || order[0] != "pagoda" {
		t.Fatalf("want most stops in proposal order, got %v (dropped %+v)", order, dropped)
	}
}

func TestScheduleDropsMuseumClosedOnMonday(t *testing.T) {
	_, dropped := schedule(t, middleFrame(), dalatFixture(), stops("museum", "lake"))
	if len(dropped) != 1 || dropped[0].PlaceID != "museum" || dropped[0].Reason != DropClosed {
		t.Fatalf("want museum dropped as closed, got %+v", dropped)
	}
}

func TestScheduleWaitsForBarToOpen(t *testing.T) {
	items, dropped := schedule(t, middleFrame(), dalatFixture(), stops("bar", "lake", "pagoda"))
	if len(dropped) != 0 {
		t.Fatalf("bar should fit in the evening, dropped %+v", dropped)
	}
	for _, it := range items {
		if it.PlaceID != nil && *it.PlaceID == "bar" && it.StartMin < hhmm(18, 0) {
			t.Fatalf("bar scheduled before it opens: %+v", it)
		}
	}
}

func TestScheduleFirstAndLastDay(t *testing.T) {
	tr := trip(2, 1, saturday, entity.PaceBalanced)
	frames := BuildFrames(tr, DefaultConstraints(tr.Pace))
	places := dalatFixture()

	day1, _ := schedule(t, frames[0], places, stops("pagoda", "lake", "view"))
	if day1[0].Kind != entity.KindArrive || day1[0].StartMin != DefaultArriveMin {
		t.Fatalf("day 1 must start with the arrival at 07:00, got %+v", day1[0])
	}
	if kinds(day1)[entity.KindCheckIn] != 1 {
		t.Fatalf("day 1 must check in, got %+v", day1)
	}

	day2, _ := schedule(t, frames[1], places, stops("cafe", "market"))
	last := day2[len(day2)-1]
	if last.Kind != entity.KindDepart || last.EndMin != DefaultDepartMin {
		t.Fatalf("last day must end with the departure at 18:00, got %+v", last)
	}
	if kinds(day2)[entity.KindCheckOut] != 1 || kinds(day2)[entity.KindDinner] != 0 {
		t.Fatalf("last day: check-out yes, dinner no (leaving at 18:00), got %v", kinds(day2))
	}
}

func TestScheduleKeepsLockedItems(t *testing.T) {
	locked := entity.Item{ID: "locked", Type: entity.ItemActivity, PlaceID: strPtr("view"), StartMin: hhmm(15, 0), EndMin: hhmm(16, 0), Locked: true}
	items, _ := schedule(t, middleFrame(), dalatFixture(), stops("pagoda", "lake", "cafe", "market"), locked)
	found := false
	for _, it := range items {
		if it.ID == "locked" {
			found = it.StartMin == hhmm(15, 0) && it.EndMin == hhmm(16, 0)
		}
		if it.PlaceID != nil && *it.PlaceID == "view" && it.ID != "locked" {
			t.Fatalf("a locked place must not be scheduled twice")
		}
	}
	if !found {
		t.Fatalf("locked item must keep its time, got %+v", items)
	}
}

func TestScheduleGenericMealWhenNoFoodPlace(t *testing.T) {
	places := dalatFixture()
	for _, id := range mealPool {
		delete(places, id)
	}
	items, _ := schedule(t, middleFrame(), places, stops("lake"))
	for _, it := range items {
		if it.Type == entity.ItemMeal && it.PlaceID != nil {
			t.Fatalf("no food places: meals must be generic, got %+v", it)
		}
	}
	if kinds(items)[entity.KindLunch] != 1 {
		t.Fatalf("want a generic lunch, got %+v", items)
	}
}

func TestReflowFollowsOrderWithTravel(t *testing.T) {
	places := dalatFixture()
	items := []entity.Item{
		activity("1", "lake", hhmm(9, 0), hhmm(10, 30)), // moved to the top by the traveller
		activity("2", "view", hhmm(8, 0), hhmm(9, 0)),
		{ID: "3", Type: entity.ItemCustom, Title: "Rest", StartMin: hhmm(11, 0), EndMin: hhmm(11, 30)},
		{ID: "4", Type: entity.ItemCustom, Title: "Locked", StartMin: hhmm(15, 0), EndMin: hhmm(16, 0), Locked: true},
	}
	out := Reflow(items, places, DefaultConstraints(entity.PaceBalanced), EstimateTravel(4))
	if out[0].StartMin != hhmm(8, 0) || out[0].DurationMin() != 90 {
		t.Fatalf("the day keeps its 08:00 start, got %+v", out[0])
	}
	if out[1].StartMin <= out[0].EndMin+15 || out[1].DurationMin() != 60 {
		t.Fatalf("view must follow the lake with travel + buffer, got %+v", out[1])
	}
	if out[2].StartMin != out[1].EndMin || out[2].DurationMin() != 30 {
		t.Fatalf("an unlocated item follows directly, got %+v", out[2])
	}
	if out[3].StartMin != hhmm(15, 0) {
		t.Fatalf("locked items never move, got %+v", out[3])
	}
}

func TestScheduleKeepsEveningPlacesForTheEvening(t *testing.T) {
	places := dalatFixture()
	places["market"].BestTimeOfDay = "evening"
	items, dropped := schedule(t, middleFrame(), places, stops("market", "lake", "pagoda"))
	if len(dropped) != 0 {
		t.Fatalf("nothing should be dropped, got %+v", dropped)
	}
	for _, it := range items {
		if it.PlaceID != nil && *it.PlaceID == "market" && it.StartMin < hhmm(17, 0) {
			t.Fatalf("an evening market belongs in the evening, got %+v", it)
		}
	}

	// On a day that ends before the evening the market still gets a slot (relaxed pass) instead of being dropped.
	f := middleFrame()
	f.End = hhmm(16, 0)
	_, dropped = schedule(t, f, places, stops("market", "lake"))
	if len(dropped) != 0 {
		t.Fatalf("relaxed pass should place the market, got %+v", dropped)
	}
}

func TestScheduleWaitsForAfternoonOpeningRatherThanDropping(t *testing.T) {
	places := dalatFixture()
	places["show"] = place("show", entity.CategoryAttraction, near(0.2, 0.2), daily(hhmm(16, 0), hhmm(22, 0)), 4.5)
	tr := trip(2, 1, saturday, entity.PaceBalanced)
	tr.DepartMin = hhmm(19, 0)
	frames := BuildFrames(tr, DefaultConstraints(tr.Pace))
	items, dropped := schedule(t, frames[1], places, stops("lake", "show"))
	if len(dropped) != 0 {
		t.Fatalf("the 16:00 show should be waited for on the last day, dropped %+v (items %+v)", dropped, items)
	}
}

func TestReflowKeepsMealsInTheirWindow(t *testing.T) {
	places := dalatFixture()
	items := []entity.Item{
		activity("1", "lake", hhmm(14, 0), hhmm(15, 0)),
		{ID: "d", Type: entity.ItemMeal, Kind: entity.KindDinner, PlaceID: strPtr("lau"), StartMin: hhmm(18, 0), EndMin: hhmm(19, 15)},
		{ID: "x", Type: entity.ItemTransport, Kind: entity.KindDepart, StartMin: hhmm(21, 0), EndMin: hhmm(21, 30)},
	}
	out := Reflow(items, places, DefaultConstraints(entity.PaceBalanced), EstimateTravel(4))
	if out[1].StartMin != hhmm(18, 0) {
		t.Fatalf("dinner must not be pulled to the afternoon, got %+v", out[1])
	}
	if out[2].StartMin != hhmm(21, 0) {
		t.Fatalf("the departure is fixed, got %+v", out[2])
	}
}

func TestFitTransportItemsMovesArrivalAndFlowsLaterItems(t *testing.T) {
	c := DefaultConstraints(entity.PaceBalanced)
	frame := DayFrame{Index: 0, Arrive: true, Start: 9 * 60, End: 21 * 60, ArriveBlock: 45, DepartBlock: DepartBlockMin}
	place := "p1"
	items := []entity.Item{
		{ID: "a", Type: entity.ItemTransport, Kind: entity.KindArrive, StartMin: 7 * 60, EndMin: 7*60 + 30},
		{ID: "b", Type: entity.ItemActivity, PlaceID: &place, StartMin: 7*60 + 45, EndMin: 8*60 + 45},
		{ID: "c", Type: entity.ItemActivity, PlaceID: &place, StartMin: 15 * 60, EndMin: 16 * 60},
	}
	n := 0
	out := FitTransportItems(items, frame, map[string]*entity.PlaceFacts{}, c, EstimateTravel(2), func() string { n++; return "new" })
	if out[0].ID != "a" || out[0].StartMin != 9*60 || out[0].EndMin != 9*60+45 {
		t.Fatalf("arrival = %+v", out[0])
	}
	if out[1].ID != "b" || out[1].StartMin < 9*60+45 || out[1].DurationMin() != 60 {
		t.Fatalf("activity should follow the arrival keeping its length: %+v", out[1])
	}
	if n != 0 {
		t.Fatal("an existing arrival must be reused")
	}
}

func TestFitTransportItemsAddsMissingDeparture(t *testing.T) {
	c := DefaultConstraints(entity.PaceBalanced)
	frame := DayFrame{Index: 1, Depart: true, Start: 8 * 60, End: 16 * 60, ArriveBlock: ArriveBlockMin, DepartBlock: 130}
	out := FitTransportItems(nil, frame, nil, c, EstimateTravel(2), func() string { return "d" })
	if len(out) != 1 || out[0].Kind != entity.KindDepart || out[0].StartMin != 16*60-130 || out[0].EndMin != 16*60 {
		t.Fatalf("departure = %+v", out)
	}
}

func TestMakeRoomForTravelOnlyPushesWhatIsTooTight(t *testing.T) {
	c := DefaultConstraints(entity.PaceBalanced)
	here, far := &entity.GeoPoint{Lat: 11.94, Lng: 108.44}, &entity.GeoPoint{Lat: 11.98, Lng: 108.44} // ~6 km
	items := []entity.Item{
		{ID: "a", Type: entity.ItemCustom, Title: "a", Location: here, StartMin: 13 * 60, EndMin: 14 * 60},
		{ID: "stay", Type: entity.ItemAccommodation, Kind: entity.KindCheckIn, Location: far, StartMin: 14 * 60, EndMin: 14*60 + 30},
		{ID: "b", Type: entity.ItemCustom, Title: "b", Location: far, StartMin: 14*60 + 40, EndMin: 15*60 + 40},
		{ID: "c", Type: entity.ItemCustom, Title: "c", Location: far, StartMin: 18 * 60, EndMin: 19 * 60},
	}
	out := MakeRoomForTravel(items, nil, c, EstimateTravel(2))
	if out[1].StartMin <= 14*60 || out[1].DurationMin() != 30 {
		t.Fatalf("check-in must wait for the ride: %+v", out[1])
	}
	if out[2].StartMin < out[1].EndMin {
		t.Fatalf("the next stop follows the check-in: %+v", out[2])
	}
	if out[3].StartMin != 18*60 {
		t.Fatalf("an item after free time does not move: %+v", out[3])
	}
	if out[0].StartMin != 13*60 {
		t.Fatal("nothing moves earlier")
	}
}

func TestScheduleLeavesTimeToReachTheStay(t *testing.T) {
	tr := trip(3, 2, monday, entity.PaceBalanced)
	c := DefaultConstraints(tr.Pace)
	frames := BuildFrames(tr, c)
	list := fixtureList()
	places := map[string]*entity.PlaceFacts{}
	for _, p := range list {
		places[p.ID] = p
	}
	stay := near(0, 5) // the chosen stay, ~5 km from the centre of the fixture places
	prop, pool := HeuristicProposal(PlanRequest{Frames: frames, Places: list, Pace: tr.Pace, Note: PlaceNote})
	used := map[string]bool{}
	var days []entity.Day
	stays := 0
	for i, f := range frames {
		items, _ := ScheduleDay(ScheduleInput{Frame: f, Day: prop.Days[i], MealPool: pool, Places: places, Used: used,
			Constraints: c, Travel: EstimateTravel(tr.PartySize), NewID: idGen(), MealNote: MealNote,
			MaxActivities: DayCapacities(frames, tr.Pace, nil)[i], StayLocation: stay})
		for _, it := range items {
			if it.Type == entity.ItemAccommodation {
				stays++
				if it.Location == nil || *it.Location != *stay {
					t.Fatalf("check-in/out must be placed at the stay: %+v", it)
				}
			}
		}
		days = append(days, entity.Day{Index: i, Items: items})
	}
	if stays != 2 {
		t.Fatalf("want a check-in and a check-out, got %d", stays)
	}
	vs := Validate(ValidationInput{Frames: frames, Days: days, Places: places, Constraints: c, Travel: EstimateTravel(tr.PartySize)})
	if HasErrors(vs) {
		t.Fatalf("a plan around a chosen stay must be valid, got %+v", vs)
	}
}
