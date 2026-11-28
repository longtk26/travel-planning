package rules

import (
	"math"

	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/entity"
)

// DefaultPrices: a standard double room per night by budget when a destination has no curated area. APPROXIMATE
// PLACEHOLDERS for 2026 Vietnam (the same values the itinerary estimate used before Epic 4).
var DefaultPrices = map[entity.BudgetTier]entity.PriceRange{
	entity.TierBudget:  {Min: 300_000, Max: 600_000},
	entity.TierMid:     {Min: 700_000, Max: 1_500_000},
	entity.TierPremium: {Min: 1_800_000, Max: 4_000_000},
}

// Unit is what a stay type rents: its capacity and price relative to a standard double room in the same area.
type Unit struct {
	Kind     string // double | family | dorm_bed | private | whole
	Capacity int
	Factor   float64
}

// Units lists the unit kinds of a type, the usual one first. Factors are APPROXIMATE PLACEHOLDERS.
func Units(t entity.StayType) []Unit {
	switch t {
	case entity.TypeHomestay:
		return []Unit{{"double", 2, 0.75}, {"family", 4, 1.3}}
	case entity.TypeHostel:
		return []Unit{{"dorm_bed", 1, 0.3}, {"private", 2, 0.8}}
	case entity.TypeResort:
		return []Unit{{"double", 2, 1.8}, {"family", 4, 3.0}}
	case entity.TypeGlamping:
		return []Unit{{"double", 2, 1.1}, {"family", 4, 1.8}}
	case entity.TypeVilla:
		return []Unit{{"whole", 10, 4.0}}
	default:
		return []Unit{{"double", 2, 1.0}, {"family", 4, 1.7}}
	}
}

// TierFromPriceLevel maps Google's price level to a budget tier ("" when unknown).
func TierFromPriceLevel(level *string) entity.BudgetTier {
	if level == nil {
		return ""
	}
	switch *level {
	case "PRICE_LEVEL_FREE", "PRICE_LEVEL_INEXPENSIVE":
		return entity.TierBudget
	case "PRICE_LEVEL_MODERATE":
		return entity.TierMid
	case "PRICE_LEVEL_EXPENSIVE", "PRICE_LEVEL_VERY_EXPENSIVE":
		return entity.TierPremium
	}
	return ""
}

// BaseRoomPrice is a standard double room per night: the stay's area at the tier, else the average of the
// destination's areas, else the national default.
func BaseRoomPrice(area *entity.Area, areas []entity.Area, tier entity.BudgetTier) entity.PriceRange {
	if area != nil {
		if p, ok := area.Prices[tier]; ok {
			return p
		}
	}
	var sum entity.PriceRange
	n := int64(0)
	for _, a := range areas {
		if p, ok := a.Prices[tier]; ok {
			sum.Min += p.Min
			sum.Max += p.Max
			n++
		}
	}
	if n > 0 {
		return entity.PriceRange{Min: roundVnd(sum.Min / n), Max: roundVnd(sum.Max / n)}
	}
	return DefaultPrices[tier]
}

// UnitPrice is the price per night of one unit: the curated price when the stay has one (it is for the usual
// unit), else the base double-room price scaled by the unit's factor.
func UnitPrice(s *entity.Stay, u Unit, usual Unit, base entity.PriceRange) (entity.PriceRange, bool) {
	if s.PriceMinVnd != nil && s.PriceMaxVnd != nil {
		f := u.Factor / usual.Factor
		return entity.PriceRange{Min: roundVnd(int64(float64(*s.PriceMinVnd) * f)), Max: roundVnd(int64(float64(*s.PriceMaxVnd) * f))}, true
	}
	return entity.PriceRange{
		Min: roundVnd(int64(math.Round(float64(base.Min) * u.Factor))),
		Max: roundVnd(int64(math.Round(float64(base.Max) * u.Factor))),
	}, false
}

// roundVnd rounds to the nearest 10.000 ₫ (prices per night are quoted that way).
func roundVnd(v int64) int64 { return (v + 5000) / 10000 * 10000 }
