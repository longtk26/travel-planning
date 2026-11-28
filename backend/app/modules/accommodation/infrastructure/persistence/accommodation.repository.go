package persistence

import (
	"context"
	"errors"
	"time"

	"github.com/longtk26/travel-planning/backend/app/models"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/internal/mapper"
	"github.com/longtk26/travel-planning/backend/app/modules/database"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	_ domain.IAreaRepository = (*AreaRepository)(nil)
	_ domain.IStayRepository = (*StayRepository)(nil)
)

func conn(ctx context.Context, db *gorm.DB) *gorm.DB {
	return database.GetDBFromContext(ctx, db).WithContext(ctx)
}

type AreaRepository struct {
	db     *gorm.DB
	mapper *mapper.AccommodationMapper
	logger zerolog.Logger
}

func NewAreaRepository(db *gorm.DB, m *mapper.AccommodationMapper, logger zerolog.Logger) domain.IAreaRepository {
	return &AreaRepository{db: db, mapper: m, logger: logger}
}

func (r *AreaRepository) ListByDestination(ctx context.Context, destinationID string) ([]entity.Area, error) {
	var rows []models.AccommodationArea
	if err := conn(ctx, r.db).Where("destination_id = ?", destinationID).Order("position, code").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]entity.Area, 0, len(rows))
	for i := range rows {
		out = append(out, r.mapper.AreaToEntity(&rows[i]))
	}
	return out, nil
}

func (r *AreaRepository) Replace(ctx context.Context, destinationID string, areas []entity.Area) (int, error) {
	db := conn(ctx, r.db)
	codes := make([]string, 0, len(areas))
	for i := range areas {
		a := areas[i]
		a.DestinationID, a.Position = destinationID, i
		row := r.mapper.AreaToModel(&a)
		row.ID = ""
		if err := db.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "destination_id"}, {Name: "code"}},
			DoUpdates: clause.AssignmentColumns([]string{"name_vi", "name_en", "description_vi", "description_en", "lat", "lng",
				"radius_km", "pros", "cons", "types", "prices", "position"}),
		}).Create(row).Error; err != nil {
			return 0, err
		}
		codes = append(codes, a.Code)
	}
	del := db.Where("destination_id = ?", destinationID)
	if len(codes) > 0 {
		del = del.Where("code NOT IN ?", codes)
	}
	res := del.Delete(&models.AccommodationArea{})
	return int(res.RowsAffected), res.Error
}

type StayRepository struct {
	db     *gorm.DB
	mapper *mapper.AccommodationMapper
	logger zerolog.Logger
}

func NewStayRepository(db *gorm.DB, m *mapper.AccommodationMapper, logger zerolog.Logger) domain.IStayRepository {
	return &StayRepository{db: db, mapper: m, logger: logger}
}

func (r *StayRepository) visible(ctx context.Context, now time.Time) *gorm.DB {
	return conn(ctx, r.db).Preload("Snapshot", "expires_at > ?", now).Where("hidden = false")
}

func (r *StayRepository) keep(rows []models.Accommodation) []entity.Stay {
	out := make([]entity.Stay, 0, len(rows))
	for i := range rows {
		if rows[i].Source == string(entity.SourceGoogle) && rows[i].Snapshot == nil {
			continue // Google content expired: nothing to show
		}
		out = append(out, r.mapper.StayToEntity(&rows[i]))
	}
	return out
}

func (r *StayRepository) ListVisible(ctx context.Context, destinationID string, now time.Time) ([]entity.Stay, error) {
	var rows []models.Accommodation
	if err := r.visible(ctx, now).Where("destination_id = ?", destinationID).Find(&rows).Error; err != nil {
		return nil, err
	}
	return r.keep(rows), nil
}

func (r *StayRepository) FindVisible(ctx context.Context, id string, now time.Time) (*entity.Stay, error) {
	var rows []models.Accommodation
	if err := r.visible(ctx, now).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return nil, err
	}
	stays := r.keep(rows)
	if len(stays) == 0 {
		return nil, domain.ErrNotFound
	}
	return &stays[0], nil
}

func (r *StayRepository) UpsertDiscovered(ctx context.Context, destinationID, googlePlaceID string, t entity.StayType, s entity.StaySnapshot) (bool, error) {
	db := conn(ctx, r.db)
	var row models.Accommodation
	err := db.Where("destination_id = ? AND google_place_id = ?", destinationID, googlePlaceID).First(&row).Error
	created := false
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		row = models.Accommodation{DestinationID: destinationID, Source: string(entity.SourceGoogle), Type: string(t), GooglePlaceID: &googlePlaceID}
		if err := db.Create(&row).Error; err != nil {
			return false, err
		}
		created = true
	case err != nil:
		return false, err
	case row.Source == string(entity.SourceGoogle) && row.Type != string(t):
		// The type is derived from Google (name, primary type): follow it, like discovered places follow Google.
		if err := db.Model(&row).Updates(map[string]any{"type": string(t), "updated_at": gorm.Expr("now()")}).Error; err != nil {
			return false, err
		}
	}
	err = db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "accommodation_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "address", "phone", "website", "maps_uri", "lat", "lng",
			"rating", "user_rating_count", "price_level", "primary_type", "fetched_at", "expires_at"}),
	}).Create(r.mapper.SnapshotToModel(row.ID, &s)).Error
	return created, err
}

func (r *StayRepository) DeleteExpiredSnapshots(ctx context.Context, now time.Time) (int64, error) {
	res := conn(ctx, r.db).Where("expires_at <= ?", now).Delete(&models.AccommodationSnapshot{})
	return res.RowsAffected, res.Error
}

func (r *StayRepository) LastDiscovery(ctx context.Context, destinationID string) (*time.Time, error) {
	var row models.AccommodationDiscovery
	err := conn(ctx, r.db).Where("destination_id = ?", destinationID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row.DiscoveredAt, nil
}

func (r *StayRepository) MarkDiscovered(ctx context.Context, destinationID string, at time.Time) error {
	return conn(ctx, r.db).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "destination_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"discovered_at"}),
	}).Create(&models.AccommodationDiscovery{DestinationID: destinationID, DiscoveredAt: at}).Error
}

func (r *StayRepository) RecordClick(ctx context.Context, stayID, channel string, tripID *string, affiliate bool) error {
	return conn(ctx, r.db).Create(&models.AccommodationClick{AccommodationID: stayID, Channel: channel, TripID: tripID, Affiliate: affiliate}).Error
}
