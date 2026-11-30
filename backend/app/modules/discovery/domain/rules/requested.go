package rules

import (
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/geo"
	"github.com/longtk26/travel-planning/backend/pkg/textnorm"
)

// Destinations on request: a traveller looks a place up (Geocoding) and the app prepares it like a seeded destination,
// with places only.

const (
	MinRequestedRadiusKm = 3.0
	MaxRequestedRadiusKm = 25.0
	// GeoTTL: Geocoding coordinates are Google content (≤ 30 days); refreshed by place_id a few days before.
	GeoTTL         = 30 * 24 * time.Hour
	GeoRefreshLead = 5 * 24 * time.Hour
	MaxQueryLength = 100
	// A "country" this small is a city-state one can plan a trip in (Singapore, Monaco); see AreaAcceptable.
	MaxCityStateKm = 100.0
	// Abroad, larger areas (California, Hokkaidō) have their center far from anything. Vietnam's provinces are exempt.
	MaxAbroadAreaKm = 400.0
)

// CountryChina: Google is blocked in mainland China and its data there is thin; travellers are warned.
const CountryChina = "CN"

var (
	ErrAreaTooBroad = errors.New("search for a town, district, province or landmark, not the whole country")
	ErrQueryInvalid = errors.New("type 2 to 100 characters")
)

// rawKeyPrefix marks keys of searches SearchKey cannot spell in a-z ("東京 tower" would become "tower").
const rawKeyPrefix = "~"

// LookupKey normalises a search so "Bến Tre", "ben tre" and "BEN TRE" share one cache entry. Searches in other scripts
// keep their own letters.
func LookupKey(q string) (string, error) {
	q = strings.TrimSpace(q)
	runes := len([]rune(q))
	if runes > MaxQueryLength {
		return "", ErrQueryInvalid
	}
	if textnorm.IsLatin(q) {
		if key := textnorm.SearchKey(q); len(key) >= 2 {
			return key, nil
		}
		return "", ErrQueryInvalid
	}
	if runes < 2 {
		return "", ErrQueryInvalid
	}
	return rawKeyPrefix + strings.ToLower(strings.Join(strings.Fields(q), " ")), nil
}

// MatchesNames reports whether a lookup key can be compared with destination names (which are kept in a-z).
func MatchesNames(key string) bool { return !strings.HasPrefix(key, rawKeyPrefix) }

// NameMatches decides whether a destination whose name contains key answers the search. Vietnamese ones do; abroad
// only the full name does, so that "York" is looked up even when New York is in the notebook.
func NameMatches(d *entity.Destination, key string) bool {
	if !d.IsRequested() || d.InVietnam() {
		return true
	}
	return slices.Contains(strings.Split(d.SearchKey, "|"), key)
}

// AreaAcceptable refuses results too broad to plan a trip in: continents, countries (but not city-states) and, abroad,
// regions too large for their center to mean anything.
func AreaAcceptable(a *entity.GeocodedArea) error {
	size := diagonalKm(a.Viewport)
	switch {
	case slices.Contains(a.Types, "continent"),
		slices.Contains(a.Types, "country") && (a.CountryCode == entity.CountryVietnam || size == 0 || size > MaxCityStateKm),
		a.CountryCode != entity.CountryVietnam && size > MaxAbroadAreaKm:
		return ErrAreaTooBroad
	}
	return nil
}

func diagonalKm(b entity.GeoBounds) float64 {
	return geo.HaversineMeters(b.Low.Lat, b.Low.Lng, b.High.Lat, b.High.Lng) / 1000
}

// AreaRadiusKm is the search radius for a geocoded area: half its viewport diagonal, between 3 and 25 km (a
// province's viewport is far larger than a trip; a single landmark's is tiny).
func AreaRadiusKm(viewport entity.GeoBounds) float64 {
	return math.Round(min(max(diagonalKm(viewport)/2, MinRequestedRadiusKm), MaxRequestedRadiusKm)*10) / 10
}

// Contains reports whether p lies inside b (which may cross the 180° meridian).
func Contains(b entity.GeoBounds, p entity.GeoPoint) bool {
	if p.Lat < b.Low.Lat || p.Lat > b.High.Lat {
		return false
	}
	if b.Low.Lng > b.High.Lng {
		return p.Lng >= b.Low.Lng || p.Lng <= b.High.Lng
	}
	return p.Lng >= b.Low.Lng && p.Lng <= b.High.Lng
}

// ContainingDestination returns the destination whose area holds p (nearest center first), so a landmark such as
// "Hồ Gươm" leads to Hà Nội instead of a new destination; nil when none does. Areas are rectangles that can reach over
// a border, so the countries must agree when both are known (Johor Bahru is not in Singapore).
func ContainingDestination(dests []entity.Destination, p entity.GeoPoint, countryCode string) *entity.Destination {
	var best *entity.Destination
	bestDist := math.MaxFloat64
	for i := range dests {
		d := &dests[i]
		if !Contains(d.Bounds, p) || (countryCode != "" && d.CountryCode != "" && countryCode != d.CountryCode) {
			continue
		}
		if dist := geo.HaversineMeters(d.Center.Lat, d.Center.Lng, p.Lat, p.Lng); dist < bestDist {
			best, bestDist = d, dist
		}
	}
	return best
}

// UniqueSlug returns base, or base-2, base-3… for the first slug not taken.
func UniqueSlug(base string, taken func(string) bool) string {
	if base == "" {
		base = "diem-den"
	}
	slug := base
	for n := 2; taken(slug); n++ {
		slug = base + "-" + strconv.Itoa(n)
	}
	return slug
}
