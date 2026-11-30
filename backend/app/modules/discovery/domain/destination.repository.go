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
	Origins   []entity.DestinationOrigin // empty = any
	ReadyOnly bool                       // skip requested destinations that are not prepared yet
}

type IDestinationRepository interface {
	List(ctx context.Context, filter DestinationFilter) ([]entity.Destination, error)
	// FindBySlug matches either the Vietnamese or the English slug.
	FindBySlug(ctx context.Context, slug string) (*entity.Destination, error)
	FindByID(ctx context.Context, id string) (*entity.Destination, error)
	// Upsert inserts or updates by slug and reports whether a new row was created.
	Upsert(ctx context.Context, destination *entity.Destination) (created bool, err error)
	MarkPlacesDiscovered(ctx context.Context, destinationID string, at time.Time) error
	// SetGoogleTimeZone keeps the time zone Google gave for a destination's places (Google content, ≤ 30 days).
	SetGoogleTimeZone(ctx context.Context, destinationID, zone string, fetched, expires time.Time) error
	// PurgeGoogleTimeZones forgets the ones past their expiry (reads already skip them).
	PurgeGoogleTimeZones(ctx context.Context, now time.Time) error

	// Destinations on request.
	// CreateRequested inserts the destination and its request. Run inside a transaction.
	CreateRequested(ctx context.Context, d *entity.Destination, r *entity.DestinationRequest) error
	FindRequest(ctx context.Context, destinationID string) (*entity.DestinationRequest, error)
	FindRequestByPlace(ctx context.Context, googlePlaceID string) (*entity.DestinationRequest, error)
	// UpdateRequest saves the preparation fields only (coordinates: UpdateGeometry; views: TouchRequestViewed).
	UpdateRequest(ctx context.Context, r *entity.DestinationRequest) error
	TouchRequestViewed(ctx context.Context, destinationID string, at time.Time) error
	// UpdateGeometry replaces a requested destination's coordinates after a Geocoding refresh and records when they
	// were fetched and expire (only those request fields; the preparation state is left alone).
	UpdateGeometry(ctx context.Context, destinationID string, center entity.GeoPoint, bounds entity.GeoBounds, radiusKm float64, fetched, expires time.Time) error
	// ClaimRequest takes the next destination to prepare (queued, stuck running, or ready but stale and recently
	// viewed) and marks it started; nil when there is none. Safe with several API processes (SKIP LOCKED).
	ClaimRequest(ctx context.Context, now time.Time, staleBefore, viewedAfter time.Time) (*entity.DestinationRequest, error)
	// GeoDue lists requests whose Google coordinates expire before the given time.
	GeoDue(ctx context.Context, before time.Time, limit int) ([]entity.DestinationRequest, error)
	CountRequestsSince(ctx context.Context, since time.Time) (int64, error)
	CountUserRequestsSince(ctx context.Context, userID string, since time.Time) (int64, error)

	// A traveller's own list of requested destinations ("Điểm đến của bạn").
	// MarkOpened adds the destination to the list, or moves it back to the top.
	MarkOpened(ctx context.Context, userID, destinationID string, at time.Time) error
	ForgetOpened(ctx context.Context, userID, destinationID string) error
	// ListOpened returns the published requested destinations on the list, last opened first.
	ListOpened(ctx context.Context, userID string, limit int) ([]entity.OpenedDestination, error)

	FindGeocode(ctx context.Context, queryKey string, now time.Time) (*entity.GeocodedArea, error)
	FindGeocodeByPlace(ctx context.Context, googlePlaceID string, now time.Time) (*entity.GeocodedArea, error)
	SaveGeocode(ctx context.Context, a *entity.GeocodedArea) error
	PurgeGeocodes(ctx context.Context, now time.Time) error
}
