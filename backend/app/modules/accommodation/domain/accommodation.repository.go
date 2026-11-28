package domain

import (
	"context"
	"errors"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/entity"
)

// ErrNotFound is returned by repositories when a record does not exist.
var ErrNotFound = errors.New("record not found")

type IAreaRepository interface {
	ListByDestination(ctx context.Context, destinationID string) ([]entity.Area, error)
	// Replace upserts the destination's areas by code and deletes the ones not listed. Returns how many were removed.
	Replace(ctx context.Context, destinationID string, areas []entity.Area) (int, error)
}

type IStayRepository interface {
	// ListVisible returns the destination's non-hidden stays; discovered ones only with an unexpired snapshot.
	ListVisible(ctx context.Context, destinationID string, now time.Time) ([]entity.Stay, error)
	// FindVisible returns one stay like ListVisible would, or ErrNotFound.
	FindVisible(ctx context.Context, id string, now time.Time) (*entity.Stay, error)
	// UpsertDiscovered saves a Google-discovered stay (keyed by destination + place id) and its snapshot, updating
	// its type (derived from Google). Reports whether the stay was created.
	UpsertDiscovered(ctx context.Context, destinationID, googlePlaceID string, t entity.StayType, s entity.StaySnapshot) (bool, error)
	DeleteExpiredSnapshots(ctx context.Context, now time.Time) (int64, error)
	LastDiscovery(ctx context.Context, destinationID string) (*time.Time, error)
	MarkDiscovered(ctx context.Context, destinationID string, at time.Time) error
	RecordClick(ctx context.Context, stayID, channel string, tripID *string, affiliate bool) error
}
