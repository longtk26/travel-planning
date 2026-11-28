package rules

import (
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
)

func TestEstimateCost(t *testing.T) {
	out := EstimateCost(CostInput{
		PartySize: 3, Nights: 2, Budget: entity.BudgetLow,
		Items: []CostItem{
			{Category: CostFood, PerPerson: PriceRange{100_000, 200_000}},
			{Category: CostTickets, PerPerson: PriceRange{50_000, 50_000}},
		},
		Legs: []TravelLeg{{CostMinVnd: 60_000, CostMaxVnd: 90_000}},
	})
	if out.Rooms != 2 {
		t.Fatalf("3 people need 2 rooms, got %d", out.Rooms)
	}
	line := func(c CostCategory) CostLine {
		for _, l := range out.Lines {
			if l.Category == c {
				return l
			}
		}
		t.Fatalf("missing line %s", c)
		return CostLine{}
	}
	if acc := line(CostAccommodation); acc.Total.Min != 2*2*300_000 || acc.Total.Max != 2*2*600_000 {
		t.Fatalf("accommodation = nights × rooms × rate, got %+v", acc)
	}
	if food := line(CostFood); food.Total.Min != 300_000 || food.PerPerson.Max != 200_000 {
		t.Fatalf("food totals per person × party, got %+v", food)
	}
	if line(CostIntercity).Included {
		t.Fatal("intercity is not estimated before Epic 3")
	}
	sub := int64(1_200_000 + 300_000 + 150_000 + 60_000)
	if other := line(CostOther); other.Total.Min != roundVnd(sub/10) {
		t.Fatalf("other = 10%% buffer of %d, got %+v", sub, other)
	}
	if out.SuggestedContributionVnd%50_000 != 0 || out.SuggestedContributionVnd < out.PerPerson.Max {
		t.Fatalf("contribution rounds the per-person max up to 50.000, got %d vs %d", out.SuggestedContributionVnd, out.PerPerson.Max)
	}
}

func TestItemCostPrefersCuratedAndUserPrices(t *testing.T) {
	ticket := int64(30_000)
	museum := place("m", entity.CategoryAttraction, nil, nil, 4)
	museum.TicketPriceVnd = &ticket
	r, cat, exact := ItemCost(&entity.Item{Type: entity.ItemActivity}, museum, entity.BudgetMid)
	if r.Min != 30_000 || r.Max != 30_000 || cat != CostTickets || !exact {
		t.Fatalf("curated ticket price wins, got %+v %s %v", r, cat, exact)
	}

	own := int64(500_000)
	r, _, exact = ItemCost(&entity.Item{Type: entity.ItemActivity, CostMinVnd: &own}, museum, entity.BudgetMid)
	if r.Min != own || !exact {
		t.Fatalf("traveller's amount wins, got %+v", r)
	}

	level := "PRICE_LEVEL_MODERATE"
	food := place("f", entity.CategoryFood, nil, nil, 4)
	food.PriceLevel = &level
	r, cat, _ = ItemCost(&entity.Item{Type: entity.ItemMeal, Kind: entity.KindDinner}, food, entity.BudgetLow)
	if r != priceLevelRanges[level] || cat != CostFood {
		t.Fatalf("price level beats the budget default, got %+v", r)
	}
}

func TestEstimateTravelModes(t *testing.T) {
	from := *near(0, 0)
	if leg := EstimateTravel(2)(from, *near(0.3, 0)); leg.Mode != ModeWalk || leg.CostMaxVnd != 0 {
		t.Fatalf("short hops are walked, got %+v", leg)
	}
	if leg := EstimateTravel(2)(from, *near(5, 0)); leg.Mode != ModeMotorbike {
		t.Fatalf("2 people ride motorbikes, got %+v", leg)
	}
	small, big := EstimateTravel(4)(from, *near(5, 0)), EstimateTravel(12)(from, *near(5, 0))
	if small.Mode != ModeCar || big.CostMinVnd <= small.CostMinVnd {
		t.Fatalf("groups take cars, bigger groups pay more: %+v vs %+v", small, big)
	}
}

func TestEarliestStartWaitsForOpening(t *testing.T) {
	hours := daily(hhmm(8, 0), hhmm(17, 0))
	if s, ok := EarliestStart(hours, monday, hhmm(7, 30), 60, 45); !ok || s != hhmm(8, 0) {
		t.Fatalf("want 08:00, got %d %v", s, ok)
	}
	if _, ok := EarliestStart(hours, monday, hhmm(6, 30), 60, 45); ok {
		t.Fatal("a 90-minute wait exceeds the limit")
	}
	if _, ok := EarliestStart(hours, monday, hhmm(16, 30), 60, 45); ok {
		t.Fatal("a visit past closing does not fit")
	}
}

func TestValidateTrip(t *testing.T) {
	tr := trip(2, 1, saturday, entity.PaceBalanced)
	tr.Interests = []string{"cafe"}
	if errs := ValidateTrip(tr, false, saturday); len(errs) != 0 {
		t.Fatalf("valid trip, got %v", errs)
	}
	tr.PartySize = 31
	tr.Nights = 0
	tr.Interests = []string{"skiing"}
	errs := ValidateTrip(tr, false, monday) // start date now in the past
	if len(errs) != 4 {
		t.Fatalf("want party size, nights, past date and interest errors, got %v", errs)
	}
}
