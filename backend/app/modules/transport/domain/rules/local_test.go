package rules

import (
	"slices"
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/entity"
)

func dalat() LocalModel {
	return NewLocalModel(nil, entity.Profile{
		Warnings: []string{"steep_passes", "foggy_passes"}, RainyMonths: []int{5, 6, 7, 8, 9, 10},
	}, true)
}

func recommended(t *testing.T, es []Estimate) Estimate {
	t.Helper()
	for _, e := range es {
		if e.Recommended {
			return e
		}
	}
	t.Fatal("nothing recommended")
	return Estimate{}
}

func find(es []Estimate, mode entity.LocalMode) *Estimate {
	for i := range es {
		if es[i].Mode == mode {
			return &es[i]
		}
	}
	return nil
}

func TestRecommendFollowsPartyAndBudget(t *testing.T) {
	m := dalat()
	cases := []struct {
		party  int
		budget string
		pace   string
		want   entity.LocalMode
		fleet  entity.Vehicle
		count  int
	}{
		{4, "budget", "balanced", entity.LocalMotorbikeRental, entity.VehicleMotorbike, 2},
		{2, "mid", "balanced", entity.LocalRideHailing, entity.VehicleBike, 2},
		{4, "mid", "packed", entity.LocalCarWithDriver, entity.VehicleCar4, 1},
		{6, "budget", "balanced", entity.LocalCarWithDriver, entity.VehicleCar7, 1},
		{12, "mid", "relaxed", entity.LocalCarWithDriver, entity.VehicleVan16, 1},
		{30, "mid", "relaxed", entity.LocalCarWithDriver, entity.VehicleCoach45, 1},
	}
	for _, c := range cases {
		got := recommended(t, m.Recommend(TripInput{PartySize: c.party, Budget: c.budget, Pace: c.pace, Days: 2}))
		if got.Mode != c.want || got.Fleet.Option.Vehicle != c.fleet || got.Fleet.Count != c.count {
			t.Errorf("%d people %s/%s: got %s %d×%s, want %s %d×%s", c.party, c.budget, c.pace,
				got.Mode, got.Fleet.Count, got.Fleet.Option.Vehicle, c.want, c.count, c.fleet)
		}
	}
}

func TestRecommendSkipsScootersForBigGroupsAndRideHailingWithoutApps(t *testing.T) {
	es := dalat().Recommend(TripInput{PartySize: 12, Budget: "budget", Days: 2})
	if find(es, entity.LocalMotorbikeRental) != nil {
		t.Error("12 people should not be offered scooters")
	}
	noApps := NewLocalModel(nil, entity.Profile{}, false)
	es = noApps.Recommend(TripInput{PartySize: 2, Budget: "mid", Days: 2})
	if find(es, entity.LocalRideHailing) != nil {
		t.Error("ride-hailing offered where no app operates")
	}
	if got := recommended(t, es); got.Mode != entity.LocalTaxi {
		t.Errorf("without apps a mid couple should take taxis, got %s", got.Mode)
	}
}

func TestRecommendCostsAndWarnings(t *testing.T) {
	m := dalat()
	in := TripInput{PartySize: 4, Budget: "budget", Pace: "balanced", Days: 2, Months: []int{7},
		DayLegsM: [][]int{{3000, 5000}, {10000}}}
	es := m.Recommend(in)

	bike := find(es, entity.LocalMotorbikeRental)
	// 2 scooters × 2 days × 100–180k + fuel 18 km × 700 × 2 scooters = 25.200
	if bike.Total.Min != 425_000 || bike.Total.Max != 745_000 {
		t.Errorf("scooters total = %+v", bike.Total)
	}
	if bike.PerPerson.Min != 106_000 {
		t.Errorf("per person = %+v", bike.PerPerson)
	}
	for _, w := range []string{"licence_helmet", "steep_passes", "foggy_passes", "rainy_season"} {
		if !slices.Contains(bike.Warnings, w) {
			t.Errorf("scooter warnings %v miss %s", bike.Warnings, w)
		}
	}
	ride := find(es, entity.LocalRideHailing)
	if ride.Rides != 3 || ride.Total.Min <= 0 || ride.PerDay != nil {
		t.Errorf("ride-hailing = %+v", ride)
	}
	if !slices.Contains(ride.Warnings, "rain_surge") {
		t.Errorf("rainy season ride-hailing should warn about surge: %v", ride.Warnings)
	}
	if bike.KmPerDay != 9 || bike.Estimated {
		t.Errorf("km/day = %d, estimated = %v", bike.KmPerDay, bike.Estimated)
	}
}

func TestRideFareMinimumAndSurge(t *testing.T) {
	car := entity.LocalOption{Vehicle: entity.VehicleCar4, PriceMinVnd: 11_000, PriceMaxVnd: 14_000, MinFareVnd: 29_000}
	if f := RideFare(car, 1000); f.Min != 29_000 || f.Max != 29_000 {
		t.Errorf("1 km ride = %+v, want the minimum fare", f)
	}
	if f := RideFare(car, 10_000); f.Min != 110_000 || f.Max != 168_000 {
		t.Errorf("10 km ride = %+v", f)
	}
}

func TestLegCostRentalIsFree(t *testing.T) {
	m := dalat()
	if _, c, ok := m.LegCost(entity.LocalMotorbikeRental, 4, 8000); !ok || c.Max != 0 {
		t.Errorf("rented scooter leg cost = %+v", c)
	}
	f, c, _ := m.LegCost(entity.LocalRideHailing, 9, 8000)
	if f.Count != 2 || c.Min != 2*RideFare(f.Option, 8000).Min {
		t.Errorf("9 people ride-hailing = %d vehicles, %+v", f.Count, c)
	}
}

func TestCuratedOptionsOverrideDefaults(t *testing.T) {
	curated := []entity.LocalOption{{Mode: entity.LocalMotorbikeRental, Vehicle: entity.VehicleMotorbike, PriceUnit: entity.PerDay, PriceMinVnd: 150_000, PriceMaxVnd: 200_000}}
	m := NewLocalModel(curated, entity.Profile{}, true)
	f, _ := m.FleetFor(entity.LocalMotorbikeRental, 2)
	if f.Option.PriceMinVnd != 150_000 {
		t.Errorf("curated scooter price not used: %+v", f.Option)
	}
	if !m.Available(entity.LocalCarWithDriver) {
		t.Error("defaults should fill the modes without curated prices")
	}
}
