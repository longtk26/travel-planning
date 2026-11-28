package rules

import (
	"slices"

	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/entity"
)

// RoomPart is a number of units of one kind.
type RoomPart struct {
	Kind  string
	Units int
	Price entity.PriceRange // per unit and night
}

// RoomOption is one way to house the whole group (E4-S3).
type RoomOption struct {
	Code        string // doubles | families | mixed | dorm | privates | whole
	Parts       []RoomPart
	Units       int
	PerNight    entity.PriceRange // all units, one night
	Total       entity.PriceRange // all units, all nights
	PerPerson   entity.PriceRange // total / party
	Recommended bool              // cheapest per person
}

// RoomOptions lists ways to split the party into units of a stay, priced with price(kind). nights ≥ 1 is used for
// totals even on a day trip (one night shown as the reference).
func RoomOptions(t entity.StayType, party, nights int, price func(Unit) entity.PriceRange) []RoomOption {
	party, nights = max(party, 1), max(nights, 1)
	units := Units(t)
	unit := func(kind string) (Unit, bool) {
		i := slices.IndexFunc(units, func(u Unit) bool { return u.Kind == kind })
		if i < 0 {
			return Unit{}, false
		}
		return units[i], true
	}
	var out []RoomOption
	add := func(code string, parts ...RoomPart) {
		o := RoomOption{Code: code}
		for _, p := range parts {
			if p.Units == 0 {
				continue
			}
			o.Parts = append(o.Parts, p)
			o.Units += p.Units
			o.PerNight.Min += p.Price.Min * int64(p.Units)
			o.PerNight.Max += p.Price.Max * int64(p.Units)
		}
		o.Total = entity.PriceRange{Min: o.PerNight.Min * int64(nights), Max: o.PerNight.Max * int64(nights)}
		o.PerPerson = entity.PriceRange{Min: roundThousand(o.Total.Min / int64(party)), Max: roundThousand(o.Total.Max / int64(party))}
		out = append(out, o)
	}
	part := func(u Unit, n int) RoomPart { return RoomPart{Kind: u.Kind, Units: n, Price: price(u)} }

	switch t {
	case entity.TypeVilla:
		u := units[0]
		add("whole", part(u, ceilDiv(party, u.Capacity)))
	case entity.TypeHostel:
		dorm, _ := unit("dorm_bed")
		private, _ := unit("private")
		add("dorm", part(dorm, party))
		add("privates", part(private, ceilDiv(party, private.Capacity)))
	default:
		double, _ := unit("double")
		add("doubles", part(double, ceilDiv(party, double.Capacity)))
		if family, ok := unit("family"); ok && party >= 3 {
			fam := party / family.Capacity
			rest := party % family.Capacity
			switch {
			case rest == 0:
				add("families", part(family, fam))
			case rest > double.Capacity:
				add("families", part(family, fam+1))
			default:
				add("mixed", part(family, fam), part(double, ceilDiv(rest, double.Capacity)))
			}
		}
	}
	best := 0
	for i := range out {
		if out[i].PerPerson.Min+out[i].PerPerson.Max < out[best].PerPerson.Min+out[best].PerPerson.Max {
			best = i
		}
	}
	out[best].Recommended = true
	return out
}

func ceilDiv(a, b int) int { return (a + b - 1) / b }

func roundThousand(v int64) int64 { return (v + 500) / 1000 * 1000 }
