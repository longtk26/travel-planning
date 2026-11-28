package rules

import (
	"fmt"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/vntime"
)

// Fixtures around Đà Lạt's centre (Hồ Xuân Hương ≈ 11.9407, 108.4415).

var (
	monday   = time.Date(2026, 12, 7, 0, 0, 0, 0, vntime.Location) // a Monday
	saturday = time.Date(2026, 12, 5, 0, 0, 0, 0, vntime.Location)
)

func hhmm(h, m int) int { return h*60 + m }

// daily returns the same opening hours every day of the week.
func daily(open, close int) []entity.WeeklyInterval {
	var out []entity.WeeklyInterval
	for d := range 7 {
		out = append(out, entity.WeeklyInterval{Open: d*MinutesPerDay + open, Close: d*MinutesPerDay + close})
	}
	return out
}

// closedOn removes one weekday (0 = Sunday) from daily hours.
func closedOn(hours []entity.WeeklyInterval, weekday int) []entity.WeeklyInterval {
	var out []entity.WeeklyInterval
	for _, iv := range hours {
		if iv.Open/MinutesPerDay != weekday {
			out = append(out, iv)
		}
	}
	return out
}

// near returns a point dx/dy kilometres east/north of the centre.
func near(dxKm, dyKm float64) *entity.GeoPoint {
	return &entity.GeoPoint{Lat: 11.9407 + dyKm/111.0, Lng: 108.4415 + dxKm/109.0}
}

func place(id, category string, loc *entity.GeoPoint, hours []entity.WeeklyInterval, score float64) *entity.PlaceFacts {
	return &entity.PlaceFacts{
		ID: id, Name: id, Category: category, DurationMin: DefaultDuration(category), Location: loc,
		Hours: hours, Score: score, Eligible: true,
	}
}

func placeMap(ps ...*entity.PlaceFacts) map[string]*entity.PlaceFacts {
	m := map[string]*entity.PlaceFacts{}
	for _, p := range ps {
		m[p.ID] = p
	}
	return m
}

func idGen() func() string {
	n := 0
	return func() string {
		n++
		return fmt.Sprintf("item-%d", n)
	}
}

func strPtr(s string) *string { return &s }

func trip(days, nights int, start time.Time, pace entity.Pace) *entity.Trip {
	return &entity.Trip{
		StartDate: start, Days: days, Nights: nights, PartySize: 4, BudgetLevel: entity.BudgetMid, Pace: pace,
		OriginCity: entity.OriginHCM, ArriveMin: DefaultArriveMin, DepartMin: DefaultDepartMin,
	}
}
