package domain

import (
	"context"
	"errors"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
)

var (
	// ErrNotFound is returned by repositories when a record does not exist.
	ErrNotFound = errors.New("record not found")
	// ErrVersionConflict means the itinerary changed since the caller loaded it.
	ErrVersionConflict = errors.New("itinerary version conflict")
)

// SaveItineraryInput replaces a trip's itinerary as one new version.
type SaveItineraryInput struct {
	TripID       string
	BaseVersion  int // the version the change was made on; the save fails with ErrVersionConflict otherwise
	Days         []entity.Day
	Reason       entity.VersionReason
	Source       *entity.GenerationSource // set when the change is a generation
	Notices      []entity.Notice          // replaces the trip's notices when non-nil
	KeepVersions int
}

type ITripRepository interface {
	Create(ctx context.Context, trip *entity.Trip) error
	FindByID(ctx context.Context, id string) (*entity.Trip, error)
	FindByIDs(ctx context.Context, ids []string) ([]entity.Trip, error)
	// UpdateSettings saves the wizard fields (party size, budget, pace, interests, must-visit, dates, times) and the
	// transport choice (Epic 3) and the stay (Epic 4).
	UpdateSettings(ctx context.Context, trip *entity.Trip) error
	// ClaimOwner attaches an anonymous trip to an account (no-op when it already has an owner). Reports a change.
	ClaimOwner(ctx context.Context, tripID, userID string) (bool, error)
	// SetOwner moves the trip to another account (ownership transfer in a group).
	SetOwner(ctx context.Context, tripID, userID string) error
	// TripIDsOwnedBy lists the trips an account owns.
	TripIDsOwnedBy(ctx context.Context, userID string) ([]string, error)
	// GetItinerary returns the current items grouped by day (trip.Days entries, empty days included).
	GetItinerary(ctx context.Context, trip *entity.Trip) (*entity.Itinerary, error)
	// SaveItinerary replaces the items, bumps the trip's version, stores a copy and prunes old copies.
	// Must run inside a transaction. Returns the new version.
	SaveItinerary(ctx context.Context, in SaveItineraryInput) (int, error)
	// ListVersions returns kept versions, newest first.
	ListVersions(ctx context.Context, tripID string) ([]entity.ItineraryVersion, error)
	FindVersion(ctx context.Context, tripID string, version int) (*entity.ItineraryVersion, error)
}

type ITemplateRepository interface {
	// Upsert inserts or updates by slug and reports whether a new row was created.
	Upsert(ctx context.Context, t *entity.Template) (bool, error)
	// ListPublished returns published templates for a destination and duration.
	ListPublished(ctx context.Context, destinationID string, days int) ([]entity.Template, error)
}

type IGenerationLogRepository interface {
	Save(ctx context.Context, log *entity.GenerationLog) error
}
