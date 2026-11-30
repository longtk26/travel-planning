// Package timezone finds the IANA time zone of a place offline, from its country and position.
package timezone

import (
	_ "embed"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata" // embed tz database so zones load in minimal containers

	"github.com/longtk26/travel-planning/backend/pkg/geo"
)

// zone.tab from the IANA tz database (public domain): country, principal location and zone.
//
//go:embed zone.tab
var zoneTab string

type zone struct {
	country  string
	name     string
	lat, lng float64
}

var zones = sync.OnceValue(func() []zone {
	var out []zone
	for line := range strings.Lines(zoneTab) {
		f := strings.Split(strings.TrimSpace(line), "\t")
		if strings.HasPrefix(line, "#") || len(f) < 3 {
			continue
		}
		lat, lng, ok := parseISO6709(f[1])
		if !ok {
			continue
		}
		out = append(out, zone{country: f[0], name: f[2], lat: lat, lng: lng})
	}
	return out
})

// Nearest is the zone of the country whose principal location is closest to the point; every country's zones are
// considered when the country is unknown. Exact for countries with one zone, approximate near borders of the others.
func Nearest(country string, lat, lng float64) string {
	if name := nearest(country, lat, lng); name != "" {
		return name
	}
	return nearest("", lat, lng)
}

func nearest(country string, lat, lng float64) string {
	best, bestDist := "", math.MaxFloat64
	for _, z := range zones() {
		if country != "" && z.country != country {
			continue
		}
		if d := geo.HaversineMeters(lat, lng, z.lat, z.lng); d < bestDist && Valid(z.name) {
			best, bestDist = z.name, d
		}
	}
	return best
}

// Valid reports whether name is an IANA zone this program can load ("" and "Local" are not).
func Valid(name string) bool {
	if name == "" || name == "Local" {
		return false
	}
	_, err := time.LoadLocation(name)
	return err == nil
}

// parseISO6709 reads "±DDMM±DDDMM" or "±DDMMSS±DDDMMSS".
func parseISO6709(s string) (lat, lng float64, ok bool) {
	if len(s) < 2 {
		return 0, 0, false
	}
	i := strings.LastIndexAny(s, "+-")
	if i <= 0 {
		return 0, 0, false
	}
	lat, ok1 := degrees(s[:i], 2)
	lng, ok2 := degrees(s[i:], 3)
	return lat, lng, ok1 && ok2
}

func degrees(s string, width int) (float64, bool) {
	sign, digits := 1.0, s[1:]
	if s[0] == '-' {
		sign = -1
	}
	if len(digits) != width+2 && len(digits) != width+4 {
		return 0, false
	}
	value, scale := 0.0, 1.0
	for from, to := 0, width; from < len(digits); from, to = to, to+2 {
		n, err := strconv.Atoi(digits[from:to])
		if err != nil {
			return 0, false
		}
		value += float64(n) / scale
		scale *= 60
	}
	return sign * value, true
}
