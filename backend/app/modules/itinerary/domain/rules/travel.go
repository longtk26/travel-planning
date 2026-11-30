package rules

import (
	"math"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/geo"
)

type TravelMode string

const (
	ModeWalk      TravelMode = "walk"
	ModeMotorbike TravelMode = "motorbike" // motorbike taxi (Grab/Be/Xanh SM Bike) or a rented scooter
	ModeCar       TravelMode = "car"       // ride-hailing car, taxi or hired car with driver
)

// TravelLeg is the estimated move between two stops. Costs are for the whole group.
type TravelLeg struct {
	Mode       TravelMode
	DistanceM  int
	Minutes    int
	CostMinVnd int64
	CostMaxVnd int64
}

// TravelFunc estimates a leg; a routing provider can replace the straight-line estimate once the map provider is
// chosen (README open question 1).
type TravelFunc func(from, to entity.GeoPoint) TravelLeg

// LegPricer prices a road move of `meters` for the whole group with the trip's local transport (Epic 3): the
// vehicle kind (sets the speed), the pickup wait and the group cost (0 for a rented vehicle, paid per day).
type LegPricer func(meters int) (mode TravelMode, waitMin int, costMin, costMax int64)

const (
	roadFactor       = 1.35 // straight line → road distance in Vietnamese cities
	walkMaxM         = 800
	walkKmh          = 4.5
	motorbikeKmh     = 25
	carKmh           = 22
	pickupWaitMin    = 5
	bikeVndPerKm     = 6_000
	bikeMinFareVnd   = 15_000
	carVndPerKm      = 13_000
	carMinFareVnd    = 30_000
	sevenSeatFactor  = 1.3
	fareSpreadFactor = 1.4 // surge, traffic and rounding: max = min × factor
)

// RoadMeters is the estimated road distance between two points.
func RoadMeters(from, to entity.GeoPoint) int {
	return int(math.Round(geo.HaversineMeters(from.Lat, from.Lng, to.Lat, to.Lng) * roadFactor))
}

// NewTravel walks under 800 m and otherwise rides with the pricer's vehicle.
func NewTravel(price LegPricer) TravelFunc {
	return func(from, to entity.GeoPoint) TravelLeg {
		meters := RoadMeters(from, to)
		km := float64(meters) / 1000
		leg := TravelLeg{DistanceM: meters}
		if meters <= walkMaxM {
			leg.Mode = ModeWalk
			leg.Minutes = max(1, int(math.Ceil(km/walkKmh*60)))
			return leg
		}
		mode, wait, costMin, costMax := price(meters)
		speed := float64(carKmh)
		if mode == ModeMotorbike {
			speed = motorbikeKmh
		}
		leg.Mode = mode
		leg.Minutes = int(math.Ceil(km/speed*60)) + wait
		leg.CostMinVnd, leg.CostMaxVnd = costMin, costMax
		return leg
	}
}

// EstimateTravel is the built-in ride-hailing estimate (used when the transport catalog is unavailable and in
// tests): a motorbike taxi per person for 1–2 travellers, otherwise cars (4 or 7 seats).
func EstimateTravel(partySize int) TravelFunc {
	return NewTravel(func(meters int) (TravelMode, int, int64, int64) {
		km := float64(meters) / 1000
		var mode TravelMode
		var cost int64
		if partySize <= 2 {
			mode = ModeMotorbike
			fare := max(int64(bikeMinFareVnd), int64(km*bikeVndPerKm))
			cost = roundVnd(fare * int64(max(partySize, 1)))
		} else {
			mode = ModeCar
			fare := float64(max(int64(carMinFareVnd), int64(km*carVndPerKm)))
			cars := 1
			switch {
			case partySize <= 4:
			case partySize <= 7:
				fare *= sevenSeatFactor
			default:
				cars = int(math.Ceil(float64(partySize) / 7))
				fare *= sevenSeatFactor
			}
			cost = roundVnd(int64(fare) * int64(cars))
		}
		return mode, pickupWaitMin, cost, roundVnd(int64(float64(cost) * fareSpreadFactor))
	})
}

// TravelAbroad estimates legs outside Vietnam: by car, without a cost (our fares are Vietnamese) and without motorbike
// taxis, which few countries have.
func TravelAbroad() TravelFunc {
	return NewTravel(func(int) (TravelMode, int, int64, int64) { return ModeCar, pickupWaitMin, 0, 0 })
}

// roundVnd rounds to the nearest 1.000 ₫.
func roundVnd(v int64) int64 {
	return (v + 500) / 1000 * 1000
}

// gapNeeded is the minimum gap between two located stops: travel time plus buffer (none for the same spot).
func gapNeeded(travel TravelFunc, from, to *entity.GeoPoint, buffer int) (int, *TravelLeg) {
	if from == nil || to == nil {
		return 0, nil
	}
	leg := travel(*from, *to)
	if leg.DistanceM < 50 {
		return 0, &leg
	}
	return leg.Minutes + buffer, &leg
}
