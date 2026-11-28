package rules

import (
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
)

// Cost estimates (E2-S8). Default prices are APPROXIMATE PLACEHOLDERS for 2026 Vietnam, per person unless noted;
// review before launch. Curated prices (ticket_price_vnd, avg_spend_vnd) and the traveller's own amounts win.

type PriceRange struct {
	Min int64 `json:"min"`
	Max int64 `json:"max"`
}

type CostCategory string

const (
	CostIntercity     CostCategory = "transport_intercity"
	CostLocal         CostCategory = "transport_local"
	CostAccommodation CostCategory = "accommodation"
	CostFood          CostCategory = "food"
	CostTickets       CostCategory = "tickets"
	CostOther         CostCategory = "other"
)

var CostCategories = []CostCategory{CostIntercity, CostLocal, CostAccommodation, CostFood, CostTickets, CostOther}

type budgetPrices struct {
	Breakfast, Meal, Cafe, Nightlife, Market, Ticket PriceRange
	RoomPerNight                                     PriceRange // per room (2 people)
}

var defaultPrices = map[entity.BudgetLevel]budgetPrices{
	entity.BudgetLow: {
		Breakfast: PriceRange{30_000, 50_000}, Meal: PriceRange{50_000, 100_000}, Cafe: PriceRange{25_000, 45_000},
		Nightlife: PriceRange{80_000, 150_000}, Market: PriceRange{50_000, 150_000}, Ticket: PriceRange{0, 100_000},
		RoomPerNight: PriceRange{300_000, 600_000},
	},
	entity.BudgetMid: {
		Breakfast: PriceRange{50_000, 90_000}, Meal: PriceRange{100_000, 200_000}, Cafe: PriceRange{40_000, 80_000},
		Nightlife: PriceRange{150_000, 300_000}, Market: PriceRange{100_000, 250_000}, Ticket: PriceRange{0, 100_000},
		RoomPerNight: PriceRange{700_000, 1_500_000},
	},
	entity.BudgetPremium: {
		Breakfast: PriceRange{120_000, 250_000}, Meal: PriceRange{250_000, 500_000}, Cafe: PriceRange{80_000, 150_000},
		Nightlife: PriceRange{300_000, 600_000}, Market: PriceRange{200_000, 500_000}, Ticket: PriceRange{0, 150_000},
		RoomPerNight: PriceRange{1_800_000, 4_000_000},
	},
}

// Google price levels as a per-person spend.
var priceLevelRanges = map[string]PriceRange{
	"PRICE_LEVEL_FREE":           {0, 0},
	"PRICE_LEVEL_INEXPENSIVE":    {30_000, 80_000},
	"PRICE_LEVEL_MODERATE":       {80_000, 200_000},
	"PRICE_LEVEL_EXPENSIVE":      {200_000, 500_000},
	"PRICE_LEVEL_VERY_EXPENSIVE": {500_000, 1_200_000},
}

func pricesFor(b entity.BudgetLevel) budgetPrices {
	if p, ok := defaultPrices[b]; ok {
		return p
	}
	return defaultPrices[entity.BudgetMid]
}

// spend picks curated average spend, then Google's price level, then the budget default.
func spend(p *entity.PlaceFacts, fallback PriceRange) (PriceRange, bool) {
	if p != nil && p.AvgSpendVnd != nil {
		return PriceRange{*p.AvgSpendVnd, *p.AvgSpendVnd}, true
	}
	if p != nil && p.PriceLevel != nil {
		if r, ok := priceLevelRanges[*p.PriceLevel]; ok {
			return r, false
		}
	}
	return fallback, false
}

// ItemCost returns the per-person cost of an item, its category and whether the amount is exact.
func ItemCost(it *entity.Item, p *entity.PlaceFacts, budget entity.BudgetLevel) (PriceRange, CostCategory, bool) {
	prices := pricesFor(budget)
	category := CostOther
	switch it.Type {
	case entity.ItemMeal:
		category = CostFood
	case entity.ItemActivity:
		if p != nil {
			switch p.Category {
			case entity.CategoryCafe, entity.CategoryFood, entity.CategoryNightlife:
				category = CostFood
			case entity.CategoryMarket:
				category = CostOther
			default:
				category = CostTickets
			}
		}
	}

	if it.CostMinVnd != nil {
		r := PriceRange{Min: *it.CostMinVnd, Max: *it.CostMinVnd}
		if it.CostMaxVnd != nil && *it.CostMaxVnd >= r.Min {
			r.Max = *it.CostMaxVnd
		}
		return r, category, r.Min == r.Max
	}

	switch it.Type {
	case entity.ItemMeal:
		fallback := prices.Meal
		if it.Kind == entity.KindBreakfast {
			fallback = prices.Breakfast
		}
		r, exact := spend(p, fallback)
		if it.Kind == entity.KindBreakfast && !exact && p != nil && p.PriceLevel != nil {
			r = PriceRange{r.Min * 6 / 10, r.Max * 6 / 10} // breakfast is lighter than the place's usual spend
		}
		return r, category, exact
	case entity.ItemActivity:
		if p == nil {
			return PriceRange{}, category, false
		}
		switch p.Category {
		case entity.CategoryCafe:
			r, exact := spend(p, prices.Cafe)
			return r, category, exact
		case entity.CategoryNightlife:
			r, exact := spend(p, prices.Nightlife)
			return r, category, exact
		case entity.CategoryFood:
			r, exact := spend(p, prices.Meal)
			return r, category, exact
		case entity.CategoryMarket:
			r, exact := spend(p, prices.Market)
			return r, category, exact
		default:
			if p.TicketPriceVnd != nil {
				return PriceRange{*p.TicketPriceVnd, *p.TicketPriceVnd}, category, true
			}
			return prices.Ticket, category, false
		}
	}
	return PriceRange{}, category, true
}

type CostItem struct {
	Category  CostCategory
	PerPerson PriceRange
}

type CostInput struct {
	PartySize int
	Nights    int
	Budget    entity.BudgetLevel
	Items     []CostItem
	Legs      []TravelLeg // group totals (0 for rented vehicles)
	// Epic 3, group totals: the chosen intercity trips (nil = not chosen yet), per-day local transport (rented
	// scooters, car with driver) and the arrival/departure transfers.
	Intercity  *PriceRange
	LocalFixed PriceRange
	Transfers  PriceRange
	// Epic 4: the chosen stay's total for all nights (the booked price when known) and its units; nil = estimate
	// rooms of two at the budget's default price.
	Accommodation *PriceRange
	StayUnits     int
}

type CostLine struct {
	Category  CostCategory `json:"category"`
	Total     PriceRange   `json:"total"`
	PerPerson PriceRange   `json:"per_person"`
	Included  bool         `json:"included"` // false = not estimated (intercity before the traveller picks one)
}

type CostBreakdown struct {
	Lines                    []CostLine `json:"lines"`
	Total                    PriceRange `json:"total"`
	PerPerson                PriceRange `json:"per_person"`
	PartySize                int        `json:"party_size"`
	Rooms                    int        `json:"rooms"`
	Nights                   int        `json:"nights"`
	SuggestedContributionVnd int64      `json:"suggested_contribution_vnd"` // per person, for the group fund (Epic 6)
	Notes                    []string   `json:"notes"`
}

const otherBufferPercent = 10

// EstimateCost totals a trip: food, tickets and other from the items, local transport from the legs,
// accommodation from nights × rooms (2 people per room), plus a 10% buffer under "other".
func EstimateCost(in CostInput) CostBreakdown {
	party := int64(max(in.PartySize, 1))
	prices := pricesFor(in.Budget)
	rooms := (in.PartySize + 1) / 2
	totals := map[CostCategory]PriceRange{}

	for _, it := range in.Items {
		t := totals[it.Category]
		t.Min += it.PerPerson.Min * party
		t.Max += it.PerPerson.Max * party
		totals[it.Category] = t
	}
	local := totals[CostLocal]
	for _, leg := range in.Legs {
		local.Min += leg.CostMinVnd
		local.Max += leg.CostMaxVnd
	}
	local.Min += in.LocalFixed.Min + in.Transfers.Min
	local.Max += in.LocalFixed.Max + in.Transfers.Max
	totals[CostLocal] = local
	if in.Accommodation != nil && in.Nights > 0 {
		totals[CostAccommodation] = *in.Accommodation
		rooms = max(in.StayUnits, 1)
	} else if in.Nights > 0 {
		totals[CostAccommodation] = PriceRange{
			Min: prices.RoomPerNight.Min * int64(rooms*in.Nights),
			Max: prices.RoomPerNight.Max * int64(rooms*in.Nights),
		}
	}
	var sub PriceRange
	for _, r := range totals {
		sub.Min += r.Min
		sub.Max += r.Max
	}
	// The buffer covers on-trip extras; intercity tickets are a known range and get none.
	o := totals[CostOther]
	o.Min += roundVnd(sub.Min * otherBufferPercent / 100)
	o.Max += roundVnd(sub.Max * otherBufferPercent / 100)
	totals[CostOther] = o
	if in.Intercity != nil {
		totals[CostIntercity] = *in.Intercity
	}

	out := CostBreakdown{PartySize: in.PartySize, Rooms: rooms, Nights: in.Nights, Notes: []string{"prices_estimated"}}
	if in.Intercity == nil {
		out.Notes = []string{"intercity_not_included", "prices_estimated"}
	}
	for _, c := range CostCategories {
		line := CostLine{Category: c, Included: c != CostIntercity || in.Intercity != nil}
		if line.Included {
			t := totals[c]
			line.Total = PriceRange{roundVnd(t.Min), roundVnd(t.Max)}
			line.PerPerson = PriceRange{roundVnd(t.Min / party), roundVnd(t.Max / party)}
			out.Total.Min += line.Total.Min
			out.Total.Max += line.Total.Max
		}
		out.Lines = append(out.Lines, line)
	}
	out.PerPerson = PriceRange{roundVnd(out.Total.Min / party), roundVnd(out.Total.Max / party)}
	out.SuggestedContributionVnd = roundUp(out.PerPerson.Max, 50_000)
	return out
}

func roundUp(v, step int64) int64 {
	if v <= 0 {
		return 0
	}
	return (v + step - 1) / step * step
}
