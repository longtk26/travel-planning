package domain

import (
	"context"
	"errors"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/entity"
)

// ErrNotFound is returned by repositories when a record does not exist.
var ErrNotFound = errors.New("record not found")

// ICatalogRepository holds the curated transport data of each destination.
type ICatalogRepository interface {
	// FindProfile returns ErrNotFound when the destination has no curated profile.
	FindProfile(ctx context.Context, destinationID string) (*entity.Profile, error)
	// ListRoutes returns the destination's routes in curated order; origin "" = every origin.
	ListRoutes(ctx context.Context, destinationID, origin string) ([]entity.IntercityRoute, error)
	ListArrivalPoints(ctx context.Context, destinationID string) ([]entity.ArrivalPoint, error)
	ListLocalOptions(ctx context.Context, destinationID string) ([]entity.LocalOption, error)

	// Seeding: everything of one destination is replaced in one call (run it inside a transaction).
	ReplaceDestination(ctx context.Context, in DestinationCatalog) (SeedCounts, error)
}

// DestinationCatalog is one destination's curated transport data. Routes reference arrival points by code.
type DestinationCatalog struct {
	DestinationID string
	Profile       entity.Profile
	ArrivalPoints []entity.ArrivalPoint
	Routes        []RouteSeed
	LocalOptions  []entity.LocalOption
}

type RouteSeed struct {
	Route            entity.IntercityRoute
	ArrivalPointCode string
}

type SeedCounts struct {
	ArrivalPoints int
	Routes        int
	LocalOptions  int
	Removed       int
}

type IProviderRepository interface {
	// UpsertCurated inserts or updates by slug and reports whether a row was created.
	UpsertCurated(ctx context.Context, p *entity.Provider) (bool, error)
	// FindCurated returns curated providers by slug, in no particular order.
	FindCurated(ctx context.Context, slugs []string) ([]entity.Provider, error)
	// ListForDestination returns visible providers bound to the destination (curated and discovered), each with its
	// snapshot when unexpired at now. Discovered providers without one are omitted (their content expired).
	ListForDestination(ctx context.Context, destinationID string, now time.Time) ([]entity.Provider, error)
	// UpsertDiscovered saves a Google-discovered provider (keyed by destination + place id) and its snapshot.
	// An existing provider keeps its type. Reports whether a provider was created.
	UpsertDiscovered(ctx context.Context, destinationID, googlePlaceID string, t entity.ProviderType, s entity.ProviderSnapshot) (bool, error)
	// DeleteExpiredSnapshots removes Google content past its expiry.
	DeleteExpiredSnapshots(ctx context.Context, now time.Time) (int64, error)
	LastDiscovery(ctx context.Context, destinationID string) (*time.Time, error)
	MarkDiscovered(ctx context.Context, destinationID string, at time.Time) error
}
