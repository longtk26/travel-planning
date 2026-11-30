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
	TimeZone         string   // IANA id; Text Search only, may be empty
}

// SearchArea is where a Text Search looks: only inside Bounds, with Region (ISO 3166-1 alpha-2, "" = none) as bias.
type SearchArea struct {
	Bounds entity.GeoBounds
	Region string
}

// BusinessDetails is a business found by name/category (Epic 3 rental providers), with contact data.
// All of it is Google content: cache at most 30 days.
type BusinessDetails struct {
	PlaceID            string
	DisplayName        string
	FormattedAddress   string
	NationalPhone      string
	InternationalPhone string
	Website            string
	MapsURI            string
	Rating             *float64
	UserRatingCount    *int
	BusinessStatus     *string
	PrimaryType        string
	Types              []string
	Location           *entity.GeoPoint
	PriceLevel         *string
}

type IGooglePlacesProvider interface {
	Enabled() bool
	// SearchText runs Text Search restricted to the area and returns up to maxResults (1-20), best match first.
	SearchText(ctx context.Context, query string, area SearchArea, maxResults int) ([]PlaceDetails, error)
	// SearchBusinesses is SearchText with a contact field mask (phone, website) instead of hours and photos.
	SearchBusinesses(ctx context.Context, query string, area SearchArea, maxResults int) ([]BusinessDetails, error)
	// GetPlaceDetails uses the fixed sync field mask; returns ErrPlaceNotFound for unknown IDs.
	GetPlaceDetails(ctx context.Context, googlePlaceID string) (*PlaceDetails, error)
	// GetPhotoURI resolves a short-lived photo URL without exposing the API key.
	GetPhotoURI(ctx context.Context, photoName string, maxWidthPx int) (string, error)
}
