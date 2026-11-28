package persistence

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/longtk26/travel-planning/backend/app/models"
	"github.com/longtk26/travel-planning/backend/app/modules/database"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/internal/mapper"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ domain.IPlaceRepository = (*PlaceRepository)(nil)

const (
	// NULL when we have no price data: such places are excluded by price_max and sorted last.
	priceExpr = "COALESCE(places.ticket_price_vnd, places.avg_spend_vnd)"
	// Great-circle distance in meters from (?, ?) using the snapshot location; params: lat, lat, lng.
	distanceExpr = "(6371000 * 2 * ASIN(SQRT(POWER(SIN(RADIANS(s.lat - ?) / 2), 2) + " +
		"COS(RADIANS(?)) * COS(RADIANS(s.lat)) * POWER(SIN(RADIANS(s.lng - ?) / 2), 2))))"
)

// Curated columns that an import may overwrite; scores, hidden and review flags are left alone.
var curatedColumns = []string{
	"source", "google_place_id", "name", "search_key", "category", "tags", "suggested_duration_min", "best_time_of_day",
	"ticket_price_vnd", "avg_spend_vnd", "area", "address", "editorial_note_vi", "editorial_note_en",
	"editorial_boost", "updated_at",
}

type PlaceRepository struct {
	db     *gorm.DB
	mapper *mapper.DiscoveryMapper
	logger zerolog.Logger
}

func NewPlaceRepository(db *gorm.DB, m *mapper.DiscoveryMapper, logger zerolog.Logger) domain.IPlaceRepository {
	return &PlaceRepository{db: db, mapper: m, logger: logger}
}

func (r *PlaceRepository) conn(ctx context.Context) *gorm.DB {
	return database.GetDBFromContext(ctx, r.db).WithContext(ctx)
}

// listQuery builds the filtered query; it is called twice (count + page) because GORM
// mutates a statement when Count runs.
func (r *PlaceRepository) listQuery(ctx context.Context, f domain.PlaceListFilter) *gorm.DB {
	q := r.conn(ctx).Model(&models.Place{}).
		Joins("LEFT JOIN place_google_snapshots s ON s.place_id = places.id AND s.expires_at > ?", f.Now).
		Where("places.destination_id = ? AND places.hidden = false", f.DestinationID)

	if f.Category != nil {
		q = q.Where("places.category = ?", string(*f.Category))
	}
	if f.SearchKey != "" {
		q = q.Where("places.search_key LIKE ?", "%"+f.SearchKey+"%")
	}
	if len(f.Tags) > 0 {
		tags, _ := json.Marshal(f.Tags)
		q = q.Where("places.tags @> ?::jsonb", string(tags))
	}
	if f.Area != nil {
		q = q.Where("LOWER(places.area) = LOWER(?)", *f.Area)
	}
	if f.PriceMaxVnd != nil {
		q = q.Where(priceExpr+" <= ?", *f.PriceMaxVnd)
	}
	if f.OpenAtMinuteOfWeek != nil {
		// Periods are deleted with their snapshot; s.place_id ensures the snapshot is still live.
		q = q.Where("s.place_id IS NOT NULL AND EXISTS (SELECT 1 FROM place_opening_periods op "+
			"WHERE op.place_id = places.id AND op.open_minute <= ? AND op.close_minute > ?)",
			*f.OpenAtMinuteOfWeek, *f.OpenAtMinuteOfWeek)
	}
	if f.EligibleOnly {
		q = q.Where("places.eligible = true")
	}
	return q
}

func (r *PlaceRepository) List(ctx context.Context, f domain.PlaceListFilter) ([]entity.Place, int64, error) {
	var total int64
	if err := r.listQuery(ctx, f).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	q := r.listQuery(ctx, f).Select("places.*")
	switch {
	case f.Sort == domain.SortByDistance && f.Near != nil:
		q = q.Order(clause.OrderBy{Expression: clause.Expr{
			SQL:                "s.lat IS NULL, " + distanceExpr + " ASC, places.score DESC NULLS LAST, places.id",
			Vars:               []any{f.Near.Lat, f.Near.Lat, f.Near.Lng},
			WithoutParentheses: true,
		}})
	case f.Sort == domain.SortByPrice:
		q = q.Order(priceExpr + " ASC NULLS LAST, places.score DESC NULLS LAST, places.id")
	default:
		// Trustworthy (eligible) places first, so a 5.0★ place with 4 reviews cannot top the list
		// just because its category has few rated places.
		q = q.Order("places.eligible DESC, places.score DESC NULLS LAST, places.name ASC, places.id")
	}

	var rows []models.Place
	err := q.Preload("Snapshot", "expires_at > ?", f.Now).Offset(f.Offset).Limit(f.Limit).Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return r.toEntities(rows), total, nil
}

func (r *PlaceRepository) FindVisibleByID(ctx context.Context, id string, now time.Time) (*entity.Place, error) {
	var row models.Place
	err := r.conn(ctx).Preload("Snapshot", "expires_at > ?", now).
		Where("id = ? AND hidden = false", id).First(&row).Error
	if err != nil {
		return nil, notFound(err)
	}
	return r.mapper.PlaceModelToEntity(&row), nil
}

func (r *PlaceRepository) FindByGooglePlaceID(ctx context.Context, googlePlaceID string) (*entity.Place, error) {
	var row models.Place
	if err := r.conn(ctx).Where("google_place_id = ?", googlePlaceID).First(&row).Error; err != nil {
		return nil, notFound(err)
	}
	return r.mapper.PlaceModelToEntity(&row), nil
}

func (r *PlaceRepository) FindByDestinationAndSearchKey(ctx context.Context, destinationID, searchKey string) ([]entity.Place, error) {
	var rows []models.Place
	err := r.conn(ctx).Where("destination_id = ? AND search_key = ?", destinationID, searchKey).
		Order("created_at").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return r.toEntities(rows), nil
}

func (r *PlaceRepository) Save(ctx context.Context, p *entity.Place) error {
	model := r.mapper.PlaceEntityToModel(p)
	return r.conn(ctx).Omit(clause.Associations).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns(curatedColumns),
	}).Create(&model).Error
}

func (r *PlaceRepository) ListForScoring(ctx context.Context, destinationID string, now time.Time) ([]entity.Place, error) {
	var rows []models.Place
	err := r.conn(ctx).Preload("Snapshot", "expires_at > ?", now).
		Where("destination_id = ?", destinationID).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return r.toEntities(rows), nil
}

func (r *PlaceRepository) FindByIDs(ctx context.Context, ids []string, now time.Time) ([]entity.Place, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []models.Place
	err := r.conn(ctx).Preload("Snapshot", "expires_at > ?", now).Where("id IN ?", ids).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return r.toEntities(rows), nil
}

func (r *PlaceRepository) SaveScores(ctx context.Context, scores map[string]entity.PlaceScore) error {
	db := r.conn(ctx)
	for id, s := range scores {
		err := db.Model(&models.Place{}).Where("id = ?", id).Updates(map[string]any{
			"score":              s.Final,
			"weighted_rating":    s.WeightedRating,
			"score_rating":       s.Rating,
			"score_review_count": s.ReviewCount,
			"score_mean_rating":  s.MeanRating,
			"score_confidence":   s.Confidence,
			"eligible":           s.Eligible,
			"score_computed_at":  s.ComputedAt,
		}).Error
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *PlaceRepository) ListDueForSync(ctx context.Context, refreshBefore time.Time, limit int) ([]entity.Place, error) {
	var rows []models.Place
	err := r.conn(ctx).Model(&models.Place{}).Select("places.*").
		Joins("LEFT JOIN place_google_snapshots s ON s.place_id = places.id").
		Where("places.google_place_id IS NOT NULL AND places.hidden = false AND places.needs_review = false").
		Where("(s.place_id IS NULL OR s.expires_at < ?)", refreshBefore).
		Order("s.expires_at ASC NULLS FIRST, places.id").
		Limit(limit).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return r.toEntities(rows), nil
}

func (r *PlaceRepository) SaveSnapshot(ctx context.Context, placeID string, s *entity.GoogleSnapshot, intervals []entity.WeeklyInterval) error {
	db := r.conn(ctx)
	model := r.mapper.SnapshotEntityToModel(placeID, s)
	err := db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "place_id"}}, UpdateAll: true}).Create(&model).Error
	if err != nil {
		return err
	}
	if err := db.Where("place_id = ?", placeID).Delete(&models.PlaceOpeningPeriod{}).Error; err != nil {
		return err
	}
	if len(intervals) == 0 {
		return nil
	}
	periods := make([]models.PlaceOpeningPeriod, 0, len(intervals))
	for _, iv := range intervals {
		periods = append(periods, models.PlaceOpeningPeriod{PlaceID: placeID, OpenMinute: iv.OpenMinute, CloseMinute: iv.CloseMinute})
	}
	return db.Create(&periods).Error
}

func (r *PlaceRepository) DeleteSnapshot(ctx context.Context, placeID string) error {
	return r.conn(ctx).Where("place_id = ?", placeID).Delete(&models.PlaceGoogleSnapshot{}).Error
}

func (r *PlaceRepository) DeleteExpiredSnapshots(ctx context.Context, now time.Time) (int64, error) {
	res := r.conn(ctx).Where("expires_at <= ?", now).Delete(&models.PlaceGoogleSnapshot{})
	return res.RowsAffected, res.Error
}

func (r *PlaceRepository) MarkHiddenForReview(ctx context.Context, placeID, reason string) error {
	return r.conn(ctx).Model(&models.Place{}).Where("id = ?", placeID).
		Updates(map[string]any{"hidden": true, "needs_review": true, "review_reason": reason}).Error
}

func (r *PlaceRepository) FlagForReview(ctx context.Context, placeID, reason string) error {
	return r.conn(ctx).Model(&models.Place{}).Where("id = ?", placeID).
		Updates(map[string]any{"needs_review": true, "review_reason": reason}).Error
}

func (r *PlaceRepository) toEntities(rows []models.Place) []entity.Place {
	out := make([]entity.Place, 0, len(rows))
	for i := range rows {
		out = append(out, *r.mapper.PlaceModelToEntity(&rows[i]))
	}
	return out
}

func notFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ErrNotFound
	}
	return err
}
