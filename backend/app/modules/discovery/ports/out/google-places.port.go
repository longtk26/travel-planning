package out

import (
	"context"
	"errors"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
)

// SKU names used for cost metrics. Rating and opening hours put Text Search and
// Place Details calls in the Enterprise tier; verify prices before launch.
type SKU string

const (
	SKUTextSearchEnterprise   SKU = "places.text_search.enterprise"
	SKUPlaceDetailsEnterprise SKU = "places.details.enterprise"
	SKUPlacePhoto             SKU = "places.photo"
)

var (
	ErrPlaceNotFound = errors.New("google place not found")
	ErrNotConfigured = errors.New("google places API key is not configured")
)

// PlaceDetails is the subset of Google Places (New) data we cache.
type PlaceDetails struct {
	PlaceID          string
	DisplayName      string
	FormattedAddress string
	Rating           *float64
	UserRatingCount  *int
	PriceLevel       *string
	BusinessStatus   *string
	OpeningHours     *entity.OpeningHours
	Location         *entity.GeoPoint
	Photos           []entity.PhotoRef
	PrimaryType      string   // Text Search only
	Types            []string // Text Search only
}

type IGooglePlacesProvider interface {
	Enabled() bool
	// SearchText runs Text Search restricted to bounds and returns up to maxResults (1-20), best match first.
	SearchText(ctx context.Context, query string, bounds entity.GeoBounds, maxResults int) ([]PlaceDetails, error)
	// GetPlaceDetails uses the fixed sync field mask; returns ErrPlaceNotFound for unknown IDs.
	GetPlaceDetails(ctx context.Context, googlePlaceID string) (*PlaceDetails, error)
	// GetPhotoURI resolves a short-lived photo URL without exposing the API key.
	GetPhotoURI(ctx context.Context, photoName string, maxWidthPx int) (string, error)
}
