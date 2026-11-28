package rules

import (
	"math"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/geo"
)

type TravelMode string

const (
	ModeWalk      TravelMode = "walk"
	ModeMotorbike TravelMode = "motorbike" // ride-hailing bike (Grab/Be/Xanh SM Bike) or own rental
	ModeCar       TravelMode = "car"       // ride-hailing car or taxi
)

// TravelLeg is the estimated move between two stops. Costs are for the whole group.
type TravelLeg struct {
	Mode       TravelMode
	DistanceM  int
	Minutes    int
	CostMinVnd int64
	CostMaxVnd int64
}

// TravelFunc estimates a leg; a routing provider can replace EstimateTravel once the map provider is chosen
// (README open question 1).
type TravelFunc func(from, to entity.GeoPoint) TravelLeg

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

// EstimateTravel estimates a leg from straight-line distance: walk under 800 m, otherwise a motorbike per person
// for 1–2 travellers or cars (4 or 7 seats) for larger groups.
func EstimateTravel(partySize int) TravelFunc {
	return func(from, to entity.GeoPoint) TravelLeg {
		meters := geo.HaversineMeters(from.Lat, from.Lng, to.Lat, to.Lng) * roadFactor
		km := meters / 1000
		leg := TravelLeg{DistanceM: int(math.Round(meters))}
		if meters <= walkMaxM {
			leg.Mode = ModeWalk
			leg.Minutes = max(1, int(math.Ceil(km/walkKmh*60)))
			return leg
		}
		if partySize <= 2 {
			leg.Mode = ModeMotorbike
			leg.Minutes = int(math.Ceil(km/motorbikeKmh*60)) + pickupWaitMin
			fare := max(int64(bikeMinFareVnd), int64(km*bikeVndPerKm))
			leg.CostMinVnd = roundVnd(fare * int64(max(partySize, 1)))
		} else {
			leg.Mode = ModeCar
			leg.Minutes = int(math.Ceil(km/carKmh*60)) + pickupWaitMin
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
			leg.CostMinVnd = roundVnd(int64(fare) * int64(cars))
		}
		leg.CostMaxVnd = roundVnd(int64(float64(leg.CostMinVnd) * fareSpreadFactor))
		return leg
	}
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
