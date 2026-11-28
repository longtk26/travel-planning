package rules

import (
	"slices"
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
)

func fixtureList() []*entity.PlaceFacts {
	var out []*entity.PlaceFacts
	for _, p := range dalatFixture() {
		out = append(out, p)
	}
	// Far-away cluster (Cầu Đất, ~20 km east) so a 2-day plan has two areas.
	out = append(out,
		place("tea", entity.CategoryViewpoint, near(20, -6), daily(hhmm(6, 0), hhmm(17, 0)), 4.7),
		place("farm", entity.CategoryAttraction, near(21, -5), daily(hhmm(7, 0), hhmm(17, 0)), 4.5),
	)
	return out
}

func proposalPlaces(p Proposal) [][]string {
	var out [][]string
	for _, d := range p.Days {
		var ids []string
		for _, s := range d.Stops {
			if !s.Backup {
				ids = append(ids, s.PlaceID)
			}
		}
		out = append(out, ids)
	}
	return out
}

func TestHeuristicIncludesMustVisitAndSkipsBarsWithoutNightlife(t *testing.T) {
	tr := trip(2, 1, saturday, entity.PaceBalanced)
	frames := BuildFrames(tr, DefaultConstraints(tr.Pace))
	prop, pool := HeuristicProposal(PlanRequest{Frames: frames, Places: fixtureList(), Pace: tr.Pace, MustVisit: []string{"museum"}})
	all := slices.Concat(proposalPlaces(prop)...)
	if !slices.Contains(all, "museum") {
		t.Fatalf("must-visit museum missing: %v", all)
	}
	if slices.Contains(all, "bar") {
		t.Fatalf("bars only for the nightlife interest: %v", all)
	}
	if len(pool) == 0 || pool[0] != "com" {
		t.Fatalf("meal pool should hold food places by score, got %v", pool)
	}
	for _, id := range all {
		if slices.Contains(pool, id) {
			t.Fatalf("food places are for meals, not activities: %v", all)
		}
	}
}

func TestHeuristicNightlifeInterest(t *testing.T) {
	tr := trip(2, 1, saturday, entity.PaceBalanced)
	frames := BuildFrames(tr, DefaultConstraints(tr.Pace))
	prop, _ := HeuristicProposal(PlanRequest{Frames: frames, Places: fixtureList(), Pace: tr.Pace, Interests: []string{"nightlife"}})
	days := proposalPlaces(prop)
	all := slices.Concat(days...)
	if !slices.Contains(all, "bar") {
		t.Fatalf("nightlife interest should add the bar: %v", all)
	}
	for _, d := range days {
		if i := slices.Index(d, "bar"); i >= 0 && i != len(d)-1 {
			t.Fatalf("the bar goes last in its day: %v", d)
		}
	}
}

func TestHeuristicGroupsFarPlacesOnOneDay(t *testing.T) {
	tr := trip(2, 1, saturday, entity.PacePacked)
	frames := BuildFrames(tr, DefaultConstraints(tr.Pace))
	prop, _ := HeuristicProposal(PlanRequest{Frames: frames, Places: fixtureList(), Pace: tr.Pace})
	days := proposalPlaces(prop)
	teaDay, farmDay := -1, -1
	for d, ids := range days {
		if slices.Contains(ids, "tea") {
			teaDay = d
		}
		if slices.Contains(ids, "farm") {
			farmDay = d
		}
	}
	if teaDay < 0 || teaDay != farmDay {
		t.Fatalf("the two Cầu Đất places should share a day: %v", days)
	}
}

func TestInterestFit(t *testing.T) {
	cafe := place("c", entity.CategoryCafe, nil, nil, 4)
	if InterestFit(cafe, nil) != 1 || InterestFit(cafe, []string{"cafe"}) <= 1 {
		t.Fatal("cafe interest should boost cafés only when picked")
	}
}

func TestHeuristicPlanSchedulesCleanly(t *testing.T) {
	tr := trip(3, 2, monday, entity.PaceBalanced)
	c := DefaultConstraints(tr.Pace)
	frames := BuildFrames(tr, c)
	list := fixtureList()
	places := map[string]*entity.PlaceFacts{}
	for _, p := range list {
		places[p.ID] = p
	}
	prop, pool := HeuristicProposal(PlanRequest{Frames: frames, Places: list, Pace: tr.Pace, Note: PlaceNote})
	used := map[string]bool{}
	var days []entity.Day
	for i, f := range frames {
		items, _ := ScheduleDay(ScheduleInput{Frame: f, Day: prop.Days[i], MealPool: pool, Places: places, Used: used,
			Constraints: c, Travel: EstimateTravel(tr.PartySize), NewID: idGen(), MealNote: MealNote,
			MaxActivities: DayCapacities(frames, tr.Pace, nil)[i]})
		days = append(days, entity.Day{Index: i, Items: items})
	}
	vs := Validate(ValidationInput{Frames: frames, Days: days, Places: places, Constraints: c, Travel: EstimateTravel(tr.PartySize)})
	if HasErrors(vs) {
		t.Fatalf("heuristic plan must be valid, got %+v", vs)
	}
}

func TestHeuristicAvoidsDaysAPlaceIsClosed(t *testing.T) {
	tr := trip(2, 1, monday, entity.PaceBalanced) // day 1 = Monday, day 2 = Tuesday
	frames := BuildFrames(tr, DefaultConstraints(tr.Pace))
	prop, _ := HeuristicProposal(PlanRequest{Frames: frames, Places: fixtureList(), Pace: tr.Pace, MustVisit: []string{"museum"}})
	if slices.Contains(proposalPlaces(prop)[0], "museum") {
		t.Fatalf("the museum is closed on Mondays and must go on day 2: %v", proposalPlaces(prop))
	}
}

func TestBackupsFillGapsWithinCapacity(t *testing.T) {
	places := dalatFixture()
	day := stops("bar") // an evening-only plan
	day.Stops = append(day.Stops, ProposedStop{PlaceID: "lake", Backup: true}, ProposedStop{PlaceID: "pagoda", Backup: true},
		ProposedStop{PlaceID: "view", Backup: true})
	c := DefaultConstraints(entity.PaceBalanced)
	items, dropped := ScheduleDay(ScheduleInput{Frame: middleFrame(), Day: day, MealPool: mealPool, Places: places,
		Used: map[string]bool{}, Constraints: c, Travel: EstimateTravel(4), NewID: idGen(), MaxActivities: 3})
	activities := 0
	for _, it := range items {
		if it.Type == entity.ItemActivity {
			activities++
		}
	}
	if activities != 3 || len(dropped) != 0 {
		t.Fatalf("want bar + 2 backups (cap 3) and no dropped backups, got %d activities, dropped %+v", activities, dropped)
	}
}

func TestNearDuplicateNames(t *testing.T) {
	if !isNearDuplicate("daokyuchoian", []string{"daokyuchoiancongdonkhach"}) || isNearDuplicate("chohoian", []string{"chodemhoian"}) {
		t.Fatal("prefix names are duplicates, different names are not")
	}
}
