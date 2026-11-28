package persistence

import (
	"context"
	"errors"
	"time"

	"github.com/longtk26/travel-planning/backend/app/models"
	"github.com/longtk26/travel-planning/backend/app/modules/database"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/internal/mapper"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ domain.IProviderRepository = (*ProviderRepository)(nil)

type ProviderRepository struct {
	db     *gorm.DB
	mapper *mapper.TransportMapper
	logger zerolog.Logger
}

func NewProviderRepository(db *gorm.DB, m *mapper.TransportMapper, logger zerolog.Logger) domain.IProviderRepository {
	return &ProviderRepository{db: db, mapper: m, logger: logger}
}

func (r *ProviderRepository) conn(ctx context.Context) *gorm.DB {
	return database.GetDBFromContext(ctx, r.db).WithContext(ctx)
}

func (r *ProviderRepository) UpsertCurated(ctx context.Context, p *entity.Provider) (bool, error) {
	row := r.mapper.ProviderToModel(p)
	row.ID, row.Source = "", string(entity.SourceCurated)
	var existing int64
	if err := r.conn(ctx).Model(&models.TransportProvider{}).Where("slug = ?", p.Slug).Count(&existing).Error; err != nil {
		return false, err
	}
	err := r.conn(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "slug"}},
		DoUpdates: clause.AssignmentColumns([]string{"destination_id", "type", "name", "phone", "zalo", "website",
			"booking_url", "app_url", "ios_store_url", "android_store_url", "google_place_id", "delivers_to_hotel",
			"deposit_vi", "deposit_en", "price_min_vnd", "price_max_vnd", "price_unit", "note_vi", "note_en",
			"verified", "verified_at", "updated_at"}),
	}).Create(row).Error
	return existing == 0, err
}

func (r *ProviderRepository) FindCurated(ctx context.Context, slugs []string) ([]entity.Provider, error) {
	if len(slugs) == 0 {
		return nil, nil
	}
	var rows []models.TransportProvider
	if err := r.conn(ctx).Where("slug IN ? AND hidden = false", slugs).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]entity.Provider, 0, len(rows))
	for i := range rows {
		out = append(out, r.mapper.ProviderToEntity(&rows[i]))
	}
	return out, nil
}

func (r *ProviderRepository) ListForDestination(ctx context.Context, destinationID string, now time.Time) ([]entity.Provider, error) {
	var rows []models.TransportProvider
	err := r.conn(ctx).
		Preload("Snapshot", "expires_at > ?", now).
		Where("destination_id = ? AND hidden = false", destinationID).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]entity.Provider, 0, len(rows))
	for i := range rows {
		if rows[i].Source == string(entity.SourceGoogle) && rows[i].Snapshot == nil {
			continue
		}
		out = append(out, r.mapper.ProviderToEntity(&rows[i]))
	}
	return out, nil
}

func (r *ProviderRepository) UpsertDiscovered(ctx context.Context, destinationID, googlePlaceID string, t entity.ProviderType, s entity.ProviderSnapshot) (bool, error) {
	db := r.conn(ctx)
	var row models.TransportProvider
	err := db.Where("destination_id = ? AND google_place_id = ?", destinationID, googlePlaceID).First(&row).Error
	created := false
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		row = models.TransportProvider{DestinationID: &destinationID, Source: string(entity.SourceGoogle), Type: string(t), GooglePlaceID: &googlePlaceID}
		if err := db.Create(&row).Error; err != nil {
			return false, err
		}
		created = true
	case err != nil:
		return false, err
	}
	snap := models.TransportProviderSnapshot{
		ProviderID: row.ID, Name: s.Name, Address: s.Address, Phone: s.Phone, Website: s.Website, MapsURI: s.MapsURI,
		Rating: s.Rating, UserRatingCount: s.UserRatingCount, FetchedAt: s.FetchedAt, ExpiresAt: s.ExpiresAt,
	}
	err = db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "provider_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "address", "phone", "website", "maps_uri", "rating", "user_rating_count", "fetched_at", "expires_at"}),
	}).Create(&snap).Error
	return created, err
}

func (r *ProviderRepository) DeleteExpiredSnapshots(ctx context.Context, now time.Time) (int64, error) {
	res := r.conn(ctx).Where("expires_at <= ?", now).Delete(&models.TransportProviderSnapshot{})
	return res.RowsAffected, res.Error
}

func (r *ProviderRepository) LastDiscovery(ctx context.Context, destinationID string) (*time.Time, error) {
	var row models.TransportProviderDiscovery
	err := r.conn(ctx).Where("destination_id = ?", destinationID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row.DiscoveredAt, nil
}

func (r *ProviderRepository) MarkDiscovered(ctx context.Context, destinationID string, at time.Time) error {
	return r.conn(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "destination_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"discovered_at"}),
	}).Create(&models.TransportProviderDiscovery{DestinationID: destinationID, DiscoveredAt: at}).Error
}
