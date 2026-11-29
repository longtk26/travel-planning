package persistence

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/longtk26/travel-planning/backend/app/models"
	"github.com/longtk26/travel-planning/backend/app/modules/database"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/internal/mapper"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ domain.IDestinationRepository = (*DestinationRepository)(nil)

type DestinationRepository struct {
	db     *gorm.DB
	mapper *mapper.DiscoveryMapper
	logger zerolog.Logger
}

func NewDestinationRepository(db *gorm.DB, m *mapper.DiscoveryMapper, logger zerolog.Logger) domain.IDestinationRepository {
	return &DestinationRepository{db: db, mapper: m, logger: logger}
}

func (r *DestinationRepository) conn(ctx context.Context) *gorm.DB {
	return database.GetDBFromContext(ctx, r.db).WithContext(ctx)
}

func (r *DestinationRepository) List(ctx context.Context, filter domain.DestinationFilter) ([]entity.Destination, error) {
	q := r.conn(ctx).Model(&models.Destination{}).
		Select("destinations.*, (SELECT count(*) FROM places p WHERE p.destination_id = destinations.id AND p.hidden = false) AS place_count")
	if len(filter.Statuses) > 0 {
		q = q.Where("status IN ?", filter.Statuses)
	}
	if filter.SearchKey != "" {
		// SearchKey only contains [a-z0-9], so it cannot inject LIKE wildcards.
		q = q.Where("search_key LIKE ?", "%"+filter.SearchKey+"%")
	}

	var rows []models.Destination
	err := q.Order("CASE status WHEN 'published' THEN 0 WHEN 'coming_soon' THEN 1 ELSE 2 END, sort_order ASC, name_vi ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	out := make([]entity.Destination, 0, len(rows))
	for i := range rows {
		out = append(out, *r.mapper.DestinationModelToEntity(&rows[i]))
	}
	return out, nil
}

func (r *DestinationRepository) FindBySlug(ctx context.Context, slug string) (*entity.Destination, error) {
	return r.first(ctx, "slug = ? OR slug_en = ?", slug, slug)
}

func (r *DestinationRepository) FindByID(ctx context.Context, id string) (*entity.Destination, error) {
	return r.first(ctx, "id = ?", id)
}

func (r *DestinationRepository) Upsert(ctx context.Context, d *entity.Destination) (bool, error) {
	existing, err := r.FindBySlug(ctx, d.Slug)
	created := errors.Is(err, domain.ErrNotFound)
	if err != nil && !created {
		return false, err
	}
	if created {
		d.ID = uuid.NewString()
	} else {
		d.ID = existing.ID
	}

	model := r.mapper.DestinationEntityToModel(d)
	err = r.conn(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "slug"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"slug_en", "name_vi", "name_en", "tagline_vi", "tagline_en", "intro_vi", "intro_en", "province",
			"center_lat", "center_lng", "bounds_low_lat", "bounds_low_lng", "bounds_high_lat", "bounds_high_lng", "radius_km",
			"hero_image_url", "hero_image_credit", "best_months", "typical_weather", "top_areas",
			"budget_per_day_min_vnd", "budget_per_day_max_vnd", "status", "search_key", "sort_order", "updated_at",
		}),
	}).Create(&model).Error
	return created, err
}

func (r *DestinationRepository) MarkPlacesDiscovered(ctx context.Context, destinationID string, at time.Time) error {
	return r.conn(ctx).Model(&models.Destination{}).Where("id = ?", destinationID).
		Update("places_discovered_at", at).Error
}

func (r *DestinationRepository) first(ctx context.Context, query string, args ...any) (*entity.Destination, error) {
	var row models.Destination
	if err := r.conn(ctx).Where(query, args...).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return r.mapper.DestinationModelToEntity(&row), nil
}
