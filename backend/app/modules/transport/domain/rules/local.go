package rules

import (
	"math"
	"slices"

	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/entity"
)

type PriceRange struct {
	Min int64 `json:"min"`
	Max int64 `json:"max"`
}

func (r PriceRange) Add(o PriceRange) PriceRange {
	return PriceRange{Min: r.Min + o.Min, Max: r.Max + o.Max}
}

// roundVnd rounds to the nearest 1.000 ₫.
func roundVnd(v int64) int64 { return (v + 500) / 1000 * 1000 }

func (r PriceRange) rounded() PriceRange {
	return PriceRange{Min: roundVnd(r.Min), Max: roundVnd(r.Max)}
}

const (
	fuelVndPerKm   = 700 // a scooter burns ~2.5 L/100 km
	rideSurge      = 1.2 // traffic, rain and night surcharges on the high end of a ride fare
	maxBikeGroup   = 8   // beyond this, a convoy of rented scooters is not a sensible suggestion
	longDayKm      = 60  // a day this long on a scooter earns a warning
	defaultLegsDay = 5
)

// DefaultLocalOptions apply when a destination has no curated price for a mode/vehicle. APPROXIMATE PLACEHOLDERS
// for 2026 Vietnam; review before launch.
var DefaultLocalOptions = []entity.LocalOption{
	{Mode: entity.LocalRideHailing, Vehicle: entity.VehicleBike, PriceUnit: entity.PerKm, PriceMinVnd: 5_000, PriceMaxVnd: 6_500, MinFareVnd: 13_000},
	{Mode: entity.LocalRideHailing, Vehicle: entity.VehicleCar4, PriceUnit: entity.PerKm, PriceMinVnd: 11_000, PriceMaxVnd: 14_000, MinFareVnd: 29_000},
	{Mode: entity.LocalRideHailing, Vehicle: entity.VehicleCar7, PriceUnit: entity.PerKm, PriceMinVnd: 13_000, PriceMaxVnd: 17_000, MinFareVnd: 35_000},
	{Mode: entity.LocalTaxi, Vehicle: entity.VehicleCar4, PriceUnit: entity.PerKm, PriceMinVnd: 14_000, PriceMaxVnd: 18_000, MinFareVnd: 20_000},
	{Mode: entity.LocalTaxi, Vehicle: entity.VehicleCar7, PriceUnit: entity.PerKm, PriceMinVnd: 16_000, PriceMaxVnd: 20_000, MinFareVnd: 25_000},
	{Mode: entity.LocalMotorbikeRental, Vehicle: entity.VehicleMotorbike, PriceUnit: entity.PerDay, PriceMinVnd: 100_000, PriceMaxVnd: 180_000,
		Requirements: []string{"driving_licence_a1", "helmet", "id_deposit"}},
	{Mode: entity.LocalCarWithDriver, Vehicle: entity.VehicleCar4, PriceUnit: entity.PerDay, PriceMinVnd: 900_000, PriceMaxVnd: 1_300_000, Requirements: []string{"book_ahead"}},
	{Mode: entity.LocalCarWithDriver, Vehicle: entity.VehicleCar7, PriceUnit: entity.PerDay, PriceMinVnd: 1_100_000, PriceMaxVnd: 1_600_000, Requirements: []string{"book_ahead"}},
	{Mode: entity.LocalCarWithDriver, Vehicle: entity.VehicleVan16, PriceUnit: entity.PerDay, PriceMinVnd: 1_600_000, PriceMaxVnd: 2_400_000, Requirements: []string{"book_ahead"}},
	{Mode: entity.LocalCarWithDriver, Vehicle: entity.VehicleCoach29, PriceUnit: entity.PerDay, PriceMinVnd: 2_600_000, PriceMaxVnd: 3_600_000, Requirements: []string{"book_ahead"}},
	{Mode: entity.LocalCarWithDriver, Vehicle: entity.VehicleCoach45, PriceUnit: entity.PerDay, PriceMinVnd: 3_600_000, PriceMaxVnd: 5_000_000, Requirements: []string{"book_ahead"}},
}

// LocalModel prices local transport at one destination: curated options (or defaults) and the profile.
type LocalModel struct {
	Options []entity.LocalOption
	Profile entity.Profile
}

// NewLocalModel uses the curated options; a mode with no curated vehicle at all falls back to the defaults,
// except ride-hailing, which exists only where the profile lists an app.
func NewLocalModel(options []entity.LocalOption, profile entity.Profile, hasRideApps bool) LocalModel {
	have := map[entity.LocalMode]bool{}
	for _, o := range options {
		have[o.Mode] = true
	}
	out := slices.Clone(options)
	for _, d := range DefaultLocalOptions {
		if have[d.Mode] || (d.Mode == entity.LocalRideHailing && !hasRideApps) {
			continue
		}
		out = append(out, d)
	}
	return LocalModel{Options: out, Profile: profile}
}

func (m LocalModel) option(mode entity.LocalMode, v entity.Vehicle) (entity.LocalOption, bool) {
	for _, o := range m.Options {
		if o.Mode == mode && o.Vehicle == v {
			return o, true
		}
	}
	return entity.LocalOption{}, false
}

// Available reports whether the mode has at least one priced vehicle here.
func (m LocalModel) Available(mode entity.LocalMode) bool {
	return slices.ContainsFunc(m.Options, func(o entity.LocalOption) bool { return o.Mode == mode })
}

// Fleet is the vehicles a mode needs for the party.
type Fleet struct {
	Option entity.LocalOption
	Count  int
}

// FleetFor picks the vehicle and count: the smallest vehicle that seats everyone, else several of the largest.
// Ride-hailing for one or two travellers uses motorbike taxis, one per person.
func (m LocalModel) FleetFor(mode entity.LocalMode, partySize int) (Fleet, bool) {
	party := max(partySize, 1)
	var candidates []entity.LocalOption
	for _, o := range m.Options {
		if o.Mode == mode {
			candidates = append(candidates, o)
		}
	}
	if len(candidates) == 0 {
		return Fleet{}, false
	}
	slices.SortFunc(candidates, func(a, b entity.LocalOption) int { return a.Vehicle.Seats() - b.Vehicle.Seats() })

	if mode == entity.LocalRideHailing && party <= 2 {
		if o, ok := m.option(mode, entity.VehicleBike); ok {
			return Fleet{Option: o, Count: party}, true
		}
	}
	if mode == entity.LocalMotorbikeRental {
		o := candidates[0]
		return Fleet{Option: o, Count: ceilDiv(party, o.Vehicle.Seats())}, true
	}
	for _, o := range candidates {
		if o.Vehicle == entity.VehicleBike {
			continue
		}
		if o.Vehicle.Seats() >= party {
			return Fleet{Option: o, Count: 1}, true
		}
	}
	largest := candidates[len(candidates)-1]
	if largest.Vehicle == entity.VehicleBike {
		return Fleet{Option: largest, Count: party}, true
	}
	return Fleet{Option: largest, Count: ceilDiv(party, largest.Vehicle.Seats())}, true
}

func ceilDiv(a, b int) int {
	if b <= 0 {
		return a
	}
	return (a + b - 1) / b
}

// RideFare is the fare of one ride of `meters` for one vehicle (min fare, per-km range, surge on the high end).
func RideFare(o entity.LocalOption, meters int) PriceRange {
	km := float64(meters) / 1000
	low := max(o.MinFareVnd, int64(math.Round(km*float64(o.PriceMinVnd))))
	high := max(o.MinFareVnd, int64(math.Round(km*float64(o.PriceMaxVnd)*rideSurge)))
	return PriceRange{Min: low, Max: max(high, low)}.rounded()
}

// LegCost is the group cost of one leg with the mode: per-ride modes pay a fare per vehicle, rented vehicles
// nothing per leg (their cost is per day).
func (m LocalModel) LegCost(mode entity.LocalMode, partySize, meters int) (Fleet, PriceRange, bool) {
	f, ok := m.FleetFor(mode, partySize)
	if !ok {
		return Fleet{}, PriceRange{}, false
	}
	if !mode.PerLeg() {
		return f, PriceRange{}, true
	}
	fare := RideFare(f.Option, meters)
	return f, PriceRange{Min: fare.Min * int64(f.Count), Max: fare.Max * int64(f.Count)}, true
}

// TripInput is what the recommendation needs to know about a trip (E3-S2).
type TripInput struct {
	PartySize int
	Budget    string // budget | mid | premium
	Pace      string // relaxed | balanced | packed
	Days      int
	Months    []int   // months the trip covers (rainy season)
	DayLegsM  [][]int // road distance of each move between stops, per day; empty = no itinerary yet
}

type Estimate struct {
	Mode         entity.LocalMode
	Fleet        Fleet
	Total        PriceRange // whole group, whole trip
	PerPerson    PriceRange
	PerDay       *PriceRange // per vehicle and day (rental modes)
	KmPerDay     int
	Rides        int  // per-ride modes: number of rides for the whole trip
	Estimated    bool // distances guessed from the pace (no itinerary yet)
	Recommended  bool
	Reasons      []string
	Warnings     []string
	Requirements []string
}

// assumed daily distance (km) and moves without an itinerary, by pace.
func assumedDay(pace string) (km float64, legs int) {
	switch pace {
	case "relaxed":
		return 12, 4
	case "packed":
		return 30, 7
	default:
		return 20, defaultLegsDay
	}
}

// Recommend estimates every available mode for the trip and marks one as recommended. The rule follows E3-S2:
// small budget groups ride scooters, mid-budget couples use ride-hailing, 5+ people hire a car or van with a driver.
func (m LocalModel) Recommend(in TripInput) []Estimate {
	days := max(in.Days, 1)
	party := max(in.PartySize, 1)

	legs := in.DayLegsM
	estimated := len(legs) == 0
	if estimated {
		km, n := assumedDay(in.Pace)
		leg := int(km * 1000 / float64(n))
		legs = make([][]int, days)
		for d := range legs {
			for range n {
				legs[d] = append(legs[d], leg)
			}
		}
	}
	totalM, rides := 0, 0
	for _, day := range legs {
		for _, l := range day {
			totalM += l
			rides++
		}
	}
	kmPerDay := int(math.Round(float64(totalM) / 1000 / float64(max(len(legs), 1))))

	var out []Estimate
	for _, mode := range entity.LocalModes {
		if mode == entity.LocalMotorbikeRental && party > maxBikeGroup {
			continue
		}
		f, ok := m.FleetFor(mode, party)
		if !ok {
			continue
		}
		e := Estimate{Mode: mode, Fleet: f, KmPerDay: kmPerDay, Estimated: estimated, Requirements: nonNil(f.Option.Requirements)}
		if mode.PerLeg() {
			for _, day := range legs {
				for _, l := range day {
					fare := RideFare(f.Option, l)
					e.Total.Min += fare.Min * int64(f.Count)
					e.Total.Max += fare.Max * int64(f.Count)
				}
			}
			e.Rides = rides
		} else {
			perDay := PriceRange{Min: f.Option.PriceMinVnd, Max: f.Option.PriceMaxVnd}
			e.PerDay = &perDay
			n := int64(f.Count * days)
			e.Total = PriceRange{Min: perDay.Min * n, Max: perDay.Max * n}
			if mode == entity.LocalMotorbikeRental {
				fuel := int64(totalM) * fuelVndPerKm / 1000 * int64(f.Count)
				e.Total = e.Total.Add(PriceRange{Min: fuel, Max: fuel})
			}
		}
		e.Total = e.Total.rounded()
		e.PerPerson = PriceRange{Min: roundVnd(e.Total.Min / int64(party)), Max: roundVnd(e.Total.Max / int64(party))}
		e.Warnings = m.warnings(mode, in.Months, kmPerDay)
		out = append(out, e)
	}

	pick, reasons := m.choose(in, party, kmPerDay)
	for i := range out {
		if out[i].Mode == pick {
			out[i].Recommended = true
			out[i].Reasons = reasons
		}
	}
	return out
}

// choose is the rule table of E3-S2; it only picks modes that are available here.
func (m LocalModel) choose(in TripInput, party, kmPerDay int) (entity.LocalMode, []string) {
	bikes := party <= maxBikeGroup && m.Available(entity.LocalMotorbikeRental)
	rides := m.Available(entity.LocalRideHailing)
	switch {
	case party >= 5:
		return entity.LocalCarWithDriver, []string{"group_size"}
	case in.Budget == "budget" && bikes && kmPerDay <= 2*longDayKm:
		return entity.LocalMotorbikeRental, []string{"budget_fit", "freedom"}
	case in.Budget == "premium" && party >= 3:
		return entity.LocalCarWithDriver, []string{"comfort"}
	case in.Pace == "packed" && party >= 3:
		return entity.LocalCarWithDriver, []string{"many_stops"}
	case rides:
		return entity.LocalRideHailing, []string{"no_vehicle_needed", "pay_per_ride"}
	case m.Available(entity.LocalTaxi):
		return entity.LocalTaxi, []string{"no_ride_hailing"}
	case bikes && in.Budget != "premium":
		return entity.LocalMotorbikeRental, []string{"no_ride_hailing"}
	default:
		return entity.LocalCarWithDriver, []string{"no_ride_hailing"}
	}
}

func overlaps(a, b []int) bool {
	return slices.ContainsFunc(a, func(x int) bool { return slices.Contains(b, x) })
}

func (m LocalModel) warnings(mode entity.LocalMode, months []int, kmPerDay int) []string {
	p := m.Profile
	rainy := overlaps(months, p.RainyMonths)
	has := func(w string) bool { return slices.Contains(p.Warnings, w) }
	out := []string{}
	switch mode {
	case entity.LocalMotorbikeRental:
		out = append(out, "licence_helmet")
		for _, w := range []string{"steep_passes", "foggy_passes", "island_roads", "heavy_traffic", "strong_sun"} {
			if has(w) {
				out = append(out, w)
			}
		}
		if rainy {
			out = append(out, "rainy_season")
		}
		if kmPerDay > longDayKm {
			out = append(out, "long_rides")
		}
	case entity.LocalRideHailing, entity.LocalTaxi:
		if rainy {
			out = append(out, "rain_surge")
		}
	}
	if rainy && (has("typhoon_season") || has("flooding_rainy_season")) {
		out = append(out, "weather_disruptions")
	}
	return out
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
