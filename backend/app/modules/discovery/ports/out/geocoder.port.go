package out

import (
	"context"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
)

// SKUGeocoding is the Geocoding API (Essentials: 10,000 free calls/month). Its daily budget is separate from the
// Places SKUs ("places.*"): the usage repository groups daily budgets by the SKU's first segment.
const SKUGeocoding SKU = "geocoding.request"

// GeocodeResult is Google content: cache at most 30 days; GooglePlaceID may be kept indefinitely.
type GeocodeResult struct {
	PlaceID  string
	Name     string // the place's own name (e.g. "Bến Tre"), not the full address
	Province string // administrative_area_level_1, when Google gives one
	// CountryCode is ISO 3166-1 alpha-2, "" when Google gives no country.
	CountryCode string
	Types       []string
	Center      entity.GeoPoint
	Viewport    entity.GeoBounds
}

type IGeocoder interface {
	Enabled() bool
	// Geocode finds a place anywhere by free text, preferring Vietnam for ambiguous names; nil (no error) when nothing matches.
	Geocode(ctx context.Context, query string) (*GeocodeResult, error)
	// GeocodePlace refreshes a known place by its Google place ID; nil when Google no longer knows it.
	GeocodePlace(ctx context.Context, placeID string) (*GeocodeResult, error)
}
