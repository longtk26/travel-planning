package persistence

import (
	"context"

	"github.com/longtk26/travel-planning/backend/app/models"
	"github.com/longtk26/travel-planning/backend/app/modules/database"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/internal/mapper"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	_ domain.ITemplateRepository      = (*TemplateRepository)(nil)
	_ domain.IGenerationLogRepository = (*GenerationLogRepository)(nil)
)

type TemplateRepository struct {
	db     *gorm.DB
	mapper *mapper.ItineraryMapper
	logger zerolog.Logger
}

func NewTemplateRepository(db *gorm.DB, m *mapper.ItineraryMapper, logger zerolog.Logger) domain.ITemplateRepository {
	return &TemplateRepository{db: db, mapper: m, logger: logger}
}

func (r *TemplateRepository) conn(ctx context.Context) *gorm.DB {
	return database.GetDBFromContext(ctx, r.db).WithContext(ctx)
}

func (r *TemplateRepository) Upsert(ctx context.Context, t *entity.Template) (bool, error) {
	var existing int64
	if err := r.conn(ctx).Model(&models.ItineraryTemplate{}).Where("slug = ?", t.Slug).Count(&existing).Error; err != nil {
		return false, err
	}
	err := r.conn(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "slug"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"destination_id", "days", "nights", "name_vi", "name_en", "description_vi", "description_en", "pace",
			"interests", "items", "status", "issues", "updated_at",
		}),
	}).Omit("id").Create(r.mapper.TemplateToModel(t)).Error
	return existing == 0, err
}

func (r *TemplateRepository) ListPublished(ctx context.Context, destinationID string, days int) ([]entity.Template, error) {
	var rows []models.ItineraryTemplate
	err := r.conn(ctx).Where("destination_id = ? AND days = ? AND status = ?", destinationID, days, string(entity.TemplatePublished)).
		Order("slug").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]entity.Template, 0, len(rows))
	for i := range rows {
		out = append(out, r.mapper.TemplateModelToEntity(&rows[i]))
	}
	return out, nil
}

type GenerationLogRepository struct {
	db     *gorm.DB
	mapper *mapper.ItineraryMapper
}

func NewGenerationLogRepository(db *gorm.DB, m *mapper.ItineraryMapper) domain.IGenerationLogRepository {
	return &GenerationLogRepository{db: db, mapper: m}
}

// Save writes outside the caller's transaction: an attempt (and its token cost) is logged even if the save fails.
func (r *GenerationLogRepository) Save(ctx context.Context, log *entity.GenerationLog) error {
	return r.db.WithContext(ctx).Create(r.mapper.GenerationToModel(log)).Error
}
