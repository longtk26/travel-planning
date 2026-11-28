package domain

import (
	"context"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
)

type PlaceSort string

const (
	SortByScore    PlaceSort = "score"
	SortByDistance PlaceSort = "distance"
	SortByPrice    PlaceSort = "price"
)

// PlaceListFilter selects visible (non-hidden) places of one destination.
// Google snapshots are only joined while they are live (expires_at > Now).
type PlaceListFilter struct {
	DestinationID      string
	Category           *entity.PlaceCategory
	SearchKey          string   // normalised substring of the name; empty = no filter
	Tags               []string // place must have all tags
	Area               *string
	PriceMaxVnd        *int64 // compares COALESCE(ticket_price, avg_spend); unknown prices are excluded
	OpenAtMinuteOfWeek *int
	EligibleOnly       bool
	Sort               PlaceSort
	Near               *entity.GeoPoint // required for SortByDistance
	Offset             int
	Limit              int
	Now                time.Time
}

type IPlaceRepository interface {
	List(ctx context.Context, filter PlaceListFilter) ([]entity.Place, int64, error)
	// FindVisibleByID returns a non-hidden place with its live snapshot, or ErrNotFound.
	FindVisibleByID(ctx context.Context, id string, now time.Time) (*entity.Place, error)
	FindByGooglePlaceID(ctx context.Context, googlePlaceID string) (*entity.Place, error)
	FindByDestinationAndSearchKey(ctx context.Context, destinationID, searchKey string) ([]entity.Place, error)
	// Save inserts a place or updates its curated fields (scores and flags are left untouched).
	Save(ctx context.Context, place *entity.Place) error

	// ListForScoring returns every place of a destination (hidden included) with its live snapshot.
	ListForScoring(ctx context.Context, destinationID string, now time.Time) ([]entity.Place, error)
	// FindByIDs returns the places with these ids (hidden included) with their live snapshots; unknown ids are skipped.
	FindByIDs(ctx context.Context, ids []string, now time.Time) ([]entity.Place, error)
	SaveScores(ctx context.Context, scores map[string]entity.PlaceScore) error

	// ListDueForSync returns visible places with a google_place_id whose snapshot is missing or
	// expires before refreshBefore, oldest first. Places flagged needs_review (e.g. not found on
	// Google) are skipped so they don't burn a call on every run until the flag is cleared.
	ListDueForSync(ctx context.Context, refreshBefore time.Time, limit int) ([]entity.Place, error)
	SaveSnapshot(ctx context.Context, placeID string, snapshot *entity.GoogleSnapshot, intervals []entity.WeeklyInterval) error
	DeleteSnapshot(ctx context.Context, placeID string) error
	DeleteExpiredSnapshots(ctx context.Context, now time.Time) (int64, error)
	MarkHiddenForReview(ctx context.Context, placeID, reason string) error
	FlagForReview(ctx context.Context, placeID, reason string) error
}
