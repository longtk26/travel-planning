package rules

import (
	"math"
	"slices"

	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/geo"
)

func distKm(a, b entity.GeoPoint) float64 {
	return geo.HaversineMeters(a.Lat, a.Lng, b.Lat, b.Lng) / 1000
}

// AssignArea returns the code of the area a stay belongs to: the closest area whose radius (with 30% slack)
// contains it, else "".
func AssignArea(p *entity.GeoPoint, areas []entity.Area) string {
	if p == nil {
		return ""
	}
	best, bestD := "", math.MaxFloat64
	for _, a := range areas {
		d := distKm(*p, a.Center)
		if d <= a.RadiusKm*1.3 && d < bestD {
			best, bestD = a.Code, d
		}
	}
	return best
}

// AreaFit is how well an area suits a trip's itinerary (E4-S1).
type AreaFit struct {
	Code     string
	KmPerDay float64 // straight-line km to the day's first stop and back from its last
	Rank     int     // 1 = best
}

// RankAreas orders areas by the distance travellers cover leaving the stay in the morning and coming back at
// night: each day counts the stay → first stop and last stop → stay legs. days holds each day's located stops in
// order; days without stops are ignored. Returns nil when the itinerary has no located stops.
func RankAreas(areas []entity.Area, days [][]entity.GeoPoint) []AreaFit {
	active := 0
	for _, d := range days {
		if len(d) > 0 {
			active++
		}
	}
	if active == 0 || len(areas) == 0 {
		return nil
	}
	out := make([]AreaFit, 0, len(areas))
	for _, a := range areas {
		total := 0.0
		for _, d := range days {
			if len(d) == 0 {
				continue
			}
			total += distKm(a.Center, d[0]) + distKm(d[len(d)-1], a.Center)
		}
		out = append(out, AreaFit{Code: a.Code, KmPerDay: math.Round(total/float64(active)*10) / 10})
	}
	slices.SortStableFunc(out, func(x, y AreaFit) int {
		switch {
		case x.KmPerDay < y.KmPerDay:
			return -1
		case x.KmPerDay > y.KmPerDay:
			return 1
		}
		return 0
	})
	for i := range out {
		out[i].Rank = i + 1
	}
	return out
}

// Centroid is the mean of the points (nil when empty).
func Centroid(days [][]entity.GeoPoint) *entity.GeoPoint {
	var lat, lng float64
	n := 0
	for _, d := range days {
		for _, p := range d {
			lat += p.Lat
			lng += p.Lng
			n++
		}
	}
	if n == 0 {
		return nil
	}
	return &entity.GeoPoint{Lat: lat / float64(n), Lng: lng / float64(n)}
}
