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
)

var (
	ErrAreaTooBroad = errors.New("search for a town, district, province or landmark, not the whole country")
	ErrQueryInvalid = errors.New("type 2 to 100 characters")
)

// LookupKey normalises a search so "Bến Tre", "ben tre" and "BEN TRE" share one cache entry.
func LookupKey(q string) (string, error) {
	q = strings.TrimSpace(q)
	key := textnorm.SearchKey(q)
	if len([]rune(q)) > MaxQueryLength || len(key) < 2 {
		return "", ErrQueryInvalid
	}
	return key, nil
}

// AreaAcceptable refuses results too broad to plan a trip in.
func AreaAcceptable(types []string) error {
	if slices.Contains(types, "country") {
		return ErrAreaTooBroad
	}
	return nil
}

// AreaRadiusKm is the search radius for a geocoded area: half its viewport diagonal, between 3 and 25 km (a
// province's viewport is far larger than a trip; a single landmark's is tiny).
func AreaRadiusKm(viewport entity.GeoBounds) float64 {
	diag := geo.HaversineMeters(viewport.Low.Lat, viewport.Low.Lng, viewport.High.Lat, viewport.High.Lng) / 1000
	return math.Round(min(max(diag/2, MinRequestedRadiusKm), MaxRequestedRadiusKm)*10) / 10
}

// Contains reports whether p lies inside b.
func Contains(b entity.GeoBounds, p entity.GeoPoint) bool {
	return p.Lat >= b.Low.Lat && p.Lat <= b.High.Lat && p.Lng >= b.Low.Lng && p.Lng <= b.High.Lng
}

// ContainingDestination returns the destination whose area holds p (nearest center first), so a landmark such as
// "Hồ Gươm" leads to Hà Nội instead of a new destination; nil when none does.
func ContainingDestination(dests []entity.Destination, p entity.GeoPoint) *entity.Destination {
	var best *entity.Destination
	bestDist := math.MaxFloat64
	for i := range dests {
		d := &dests[i]
		if !Contains(d.Bounds, p) {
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
