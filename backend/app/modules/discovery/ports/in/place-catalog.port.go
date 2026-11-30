package in

import (
	"context"
	"errors"
)

// ErrDestinationNotFound is returned when a destination does not exist or is not published.
var ErrDestinationNotFound = errors.New("destination not found")

// IPlaceCatalog is the read-only view of destinations and places that the itinerary module (Epic 2) plans with.
// Implemented by DiscoveryUseCases. Google content (location, hours, price level, name of discovered places)
// is read live from snapshots and must not be stored by callers beyond Google's 30-day limit.
type IPlaceCatalog interface {
	// FindPlanningDestination matches a published destination by its Vietnamese or English slug.
	FindPlanningDestination(ctx context.Context, slug string) (PlanningDestination, error)
	FindPlanningDestinationByID(ctx context.Context, id string) (PlanningDestination, error)
	// ListPlanningPlaces returns the visible places of a destination with their live Google data.
	ListPlanningPlaces(ctx context.Context, destinationID string) ([]PlanningPlace, error)
	// GetPlanningPlaces returns places by id (hidden ones included, flagged); unknown ids are absent from the map.
	GetPlanningPlaces(ctx context.Context, ids []string) (map[string]PlanningPlace, error)
}

type PlanningDestination struct {
	ID     string
	Slug   string
	SlugEn string
	NameVi string
	NameEn string
	// Requested: prepared on a traveller's request, with places only (no curated stays, transport or templates).
	Requested bool
	// Abroad: outside Vietnam, so our Vietnamese prices and transport do not apply. CountryCode is ISO 3166-1 alpha-2,
	// "" when unknown.
	Abroad      bool
	CountryCode string
}

type GeoPoint struct {
	Lat float64
	Lng float64
}

// WeeklyInterval is an opening interval in minutes since Sunday 00:00, local to the destination: [Open, Close).
type WeeklyInterval struct {
	Open  int
	Close int
}

type PlanningPlace struct {
	ID                   string
	DestinationID        string
	GooglePlaceID        *string
	Name                 string
	Category             string
	Tags                 []string
	SuggestedDurationMin *int
	BestTimeOfDay        *string
	TicketPriceVnd       *int64
	AvgSpendVnd          *int64
	Area                 *string
	EditorialNoteVi      string // our curated note (permanent)
	EditorialNoteEn      string
	Score                float64
	Eligible             bool
	Hidden               bool

	// Live Google data; nil when there is no unexpired snapshot.
	Location        *GeoPoint
	OpeningHours    []WeeklyInterval // nil = unknown
	PriceLevel      *string
	Rating          *float64
	UserRatingCount *int
}
