package in

import (
	"context"
	"errors"
)

var (
	// ErrGoogleDisabled means no Google Places API key is configured.
	ErrGoogleDisabled = errors.New("google places is not configured")
	// ErrGoogleQuota means the daily budget or the SKU's monthly free-tier cap is used up.
	ErrGoogleQuota = errors.New("google places quota reached")
)

// IBusinessSearch lets other modules find businesses on Google (Epic 3: motorbike/car rental providers) through
// the discovery module (Epic 4: places to stay), so every call goes through the same reservation against the
// free-tier caps.
// Implemented by DiscoveryUseCases. Results are Google content: store them at most 30 days.
type IBusinessSearch interface {
	// ListPlanningDestinations returns the published curated destinations (not the ones prepared on request).
	ListPlanningDestinations(ctx context.Context) ([]PlanningDestination, error)
	// SearchBusinesses runs one reserved Text Search (Enterprise SKU) inside the destination's bounds.
	SearchBusinesses(ctx context.Context, destinationID, query string, maxResults int) ([]Business, error)
}

type Business struct {
	GooglePlaceID    string
	Name             string
	FormattedAddress string
	Phone            string // national format, e.g. "0263 3822 222"; may be empty
	Website          string
	MapsURI          string
	Rating           *float64
	UserRatingCount  *int
	ClosedPermanent  bool
	PrimaryType      string
	Types            []string
	Location         *GeoPoint
	PriceLevel       *string // PRICE_LEVEL_INEXPENSIVE … PRICE_LEVEL_VERY_EXPENSIVE
}
