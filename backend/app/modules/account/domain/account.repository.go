package domain

import (
	"context"
	"errors"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/account/domain/entity"
)

var ErrNotFound = errors.New("record not found")

type IUserRepository interface {
	// UpsertGoogle creates or refreshes the account of a Google identity (keyed by the Google subject id).
	UpsertGoogle(ctx context.Context, id entity.Identity, at time.Time) (*entity.User, error)
	FindByID(ctx context.Context, id string) (*entity.User, error)
	// FindByEmail matches case-insensitively; ErrNotFound when no account has it.
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	// TouchSeen records that the user is using the app: when, and on which day (Vietnam time).
	TouchSeen(ctx context.Context, userID string, at, day time.Time) error
}

type ISessionRepository interface {
	Create(ctx context.Context, s *entity.Session) error
	// FindActive finds a live session by its current token hash, or by the previous hash when it was rotated after
	// graceSince. Returns ErrNotFound otherwise.
	FindActive(ctx context.Context, tokenHash string, now, graceSince time.Time) (*entity.Session, error)
	// Rotate replaces the token of a session if it still has oldHash (another request may have rotated it first).
	Rotate(ctx context.Context, sessionID, oldHash, newHash string, now, expiresAt time.Time) (bool, error)
	Revoke(ctx context.Context, tokenHash string, now time.Time) error
}
