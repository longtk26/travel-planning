package persistence

import (
	"context"
	"errors"
	"time"

	"github.com/longtk26/travel-planning/backend/app/models"
	"github.com/longtk26/travel-planning/backend/app/modules/account/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/account/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/database"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	_ domain.IUserRepository    = (*UserRepository)(nil)
	_ domain.ISessionRepository = (*SessionRepository)(nil)
)

func conn(ctx context.Context, db *gorm.DB) *gorm.DB {
	return database.GetDBFromContext(ctx, db).WithContext(ctx)
}

func userEntity(r *models.User) *entity.User {
	return &entity.User{ID: r.ID, GoogleSub: r.GoogleSub, Email: r.Email, Name: r.Name, AvatarURL: r.AvatarURL,
		Locale: r.Locale, CreatedAt: r.CreatedAt, LastLoginAt: r.LastLoginAt, LastSeenAt: r.LastSeenAt}
}

type UserRepository struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) domain.IUserRepository { return &UserRepository{db: db} }

func (r *UserRepository) UpsertGoogle(ctx context.Context, id entity.Identity, at time.Time) (*entity.User, error) {
	row := models.User{GoogleSub: id.Sub, Email: id.Email, Name: id.Name, AvatarURL: id.Picture, Locale: id.Locale, LastLoginAt: &at}
	err := conn(ctx, r.db).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "google_sub"}},
		DoUpdates: clause.AssignmentColumns([]string{"email", "name", "avatar_url", "locale", "last_login_at", "updated_at"}),
	}, clause.Returning{}).Create(&row).Error
	if err != nil {
		return nil, err
	}
	return userEntity(&row), nil
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*entity.User, error) {
	var row models.User
	err := conn(ctx, r.db).Where("id = ?", id).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return userEntity(&row), nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	var row models.User
	err := conn(ctx, r.db).Where("lower(email) = lower(?)", email).Order("last_login_at DESC NULLS LAST").First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return userEntity(&row), nil
}

func (r *UserRepository) TouchSeen(ctx context.Context, userID string, at, day time.Time) error {
	return conn(ctx, r.db).Exec(`
		WITH seen AS (UPDATE users SET last_seen_at = ? WHERE id = ? RETURNING id)
		INSERT INTO user_active_days (user_id, day) SELECT id, ?::date FROM seen ON CONFLICT DO NOTHING`,
		at, userID, day.Format("2006-01-02")).Error
}

type SessionRepository struct{ db *gorm.DB }

func NewSessionRepository(db *gorm.DB) domain.ISessionRepository { return &SessionRepository{db: db} }

func (r *SessionRepository) Create(ctx context.Context, s *entity.Session) error {
	row := models.UserSession{UserID: s.UserID, TokenHash: s.TokenHash, RotatedAt: s.RotatedAt, ExpiresAt: s.ExpiresAt, UserAgent: s.UserAgent}
	if err := conn(ctx, r.db).Create(&row).Error; err != nil {
		return err
	}
	s.ID = row.ID
	return nil
}

func (r *SessionRepository) FindActive(ctx context.Context, tokenHash string, now, graceSince time.Time) (*entity.Session, error) {
	var row models.UserSession
	err := conn(ctx, r.db).
		Where("revoked_at IS NULL AND expires_at > ?", now).
		Where("token_hash = ? OR (previous_token_hash = ? AND rotated_at > ?)", tokenHash, tokenHash, graceSince).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &entity.Session{ID: row.ID, UserID: row.UserID, TokenHash: row.TokenHash, PreviousTokenHash: row.PreviousTokenHash,
		RotatedAt: row.RotatedAt, ExpiresAt: row.ExpiresAt, RevokedAt: row.RevokedAt, UserAgent: row.UserAgent}, nil
}

func (r *SessionRepository) Rotate(ctx context.Context, sessionID, oldHash, newHash string, now, expiresAt time.Time) (bool, error) {
	res := conn(ctx, r.db).Model(&models.UserSession{}).Where("id = ? AND token_hash = ?", sessionID, oldHash).
		Updates(map[string]any{"previous_token_hash": oldHash, "token_hash": newHash, "rotated_at": now, "expires_at": expiresAt})
	return res.RowsAffected == 1, res.Error
}

func (r *SessionRepository) Revoke(ctx context.Context, tokenHash string, now time.Time) error {
	return conn(ctx, r.db).Model(&models.UserSession{}).Where("token_hash = ? OR previous_token_hash = ?", tokenHash, tokenHash).
		Update("revoked_at", now).Error
}
