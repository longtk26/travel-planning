package domain

import (
	"context"
	"errors"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
)

// ErrNotFound is returned by repositories when a record does not exist.
var ErrNotFound = errors.New("record not found")

type DestinationFilter struct {
	SearchKey string // normalised substring; empty = no filter
	Statuses  []entity.DestinationStatus
}

type IDestinationRepository interface {
	List(ctx context.Context, filter DestinationFilter) ([]entity.Destination, error)
	// FindBySlug matches either the Vietnamese or the English slug.
	FindBySlug(ctx context.Context, slug string) (*entity.Destination, error)
	FindByID(ctx context.Context, id string) (*entity.Destination, error)
	// Upsert inserts or updates by slug and reports whether a new row was created.
	Upsert(ctx context.Context, destination *entity.Destination) (created bool, err error)
	MarkPlacesDiscovered(ctx context.Context, destinationID string, at time.Time) error
}
