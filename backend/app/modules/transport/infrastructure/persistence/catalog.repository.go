package persistence

import (
	"context"
	"errors"

	"github.com/longtk26/travel-planning/backend/app/models"
	"github.com/longtk26/travel-planning/backend/app/modules/database"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/internal/mapper"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ domain.ICatalogRepository = (*CatalogRepository)(nil)

type CatalogRepository struct {
	db     *gorm.DB
	mapper *mapper.TransportMapper
	logger zerolog.Logger
}

func NewCatalogRepository(db *gorm.DB, m *mapper.TransportMapper, logger zerolog.Logger) domain.ICatalogRepository {
	return &CatalogRepository{db: db, mapper: m, logger: logger}
}

func (r *CatalogRepository) conn(ctx context.Context) *gorm.DB {
	return database.GetDBFromContext(ctx, r.db).WithContext(ctx)
}

func (r *CatalogRepository) FindProfile(ctx context.Context, destinationID string) (*entity.Profile, error) {
	var row models.DestinationTransportProfile
	err := r.conn(ctx).Where("destination_id = ?", destinationID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return r.mapper.ProfileToEntity(&row), nil
}

func (r *CatalogRepository) ListRoutes(ctx context.Context, destinationID, origin string) ([]entity.IntercityRoute, error) {
	q := r.conn(ctx).Where("destination_id = ?", destinationID)
	if origin != "" {
		q = q.Where("origin_city = ?", origin)
	}
	var rows []models.IntercityRoute
	if err := q.Order("origin_city, position, slug").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]entity.IntercityRoute, 0, len(rows))
	for i := range rows {
		out = append(out, r.mapper.RouteToEntity(&rows[i]))
	}
	return out, nil
}

func (r *CatalogRepository) ListArrivalPoints(ctx context.Context, destinationID string) ([]entity.ArrivalPoint, error) {
	var rows []models.TransportArrivalPoint
	if err := r.conn(ctx).Where("destination_id = ?", destinationID).Order("position, code").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]entity.ArrivalPoint, 0, len(rows))
	for i := range rows {
		out = append(out, r.mapper.ArrivalPointToEntity(&rows[i]))
	}
	return out, nil
}

func (r *CatalogRepository) ListLocalOptions(ctx context.Context, destinationID string) ([]entity.LocalOption, error) {
	var rows []models.LocalTransportOption
	if err := r.conn(ctx).Where("destination_id = ?", destinationID).Order("mode, vehicle").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]entity.LocalOption, 0, len(rows))
	for i := range rows {
		out = append(out, r.mapper.LocalOptionToEntity(&rows[i]))
	}
	return out, nil
}

// ReplaceDestination upserts by natural key (code, slug) so ids stay stable for trips that reference a route,
// then deletes what the seed no longer lists (trips' references are set to NULL by the foreign keys).
func (r *CatalogRepository) ReplaceDestination(ctx context.Context, in domain.DestinationCatalog) (domain.SeedCounts, error) {
	db := r.conn(ctx)
	var counts domain.SeedCounts

	profile := r.mapper.ProfileToModel(&in.Profile)
	profile.DestinationID = in.DestinationID
	if err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "destination_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"warnings", "rainy_months", "walkable_center", "provider_slugs", "note_vi", "note_en", "updated_at"}),
	}).Create(profile).Error; err != nil {
		return counts, err
	}

	pointIDs := map[string]string{}
	codes := make([]string, 0, len(in.ArrivalPoints))
	for i := range in.ArrivalPoints {
		p := in.ArrivalPoints[i]
		p.DestinationID, p.Position = in.DestinationID, i
		row := r.mapper.ArrivalPointToModel(&p)
		row.ID = ""
		if err := db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "destination_id"}, {Name: "code"}},
			DoUpdates: clause.AssignmentColumns([]string{"kind", "name_vi", "name_en", "lat", "lng", "transfers", "position"}),
		}, clause.Returning{Columns: []clause.Column{{Name: "id"}}}).Create(row).Error; err != nil {
			return counts, err
		}
		pointIDs[p.Code] = row.ID
		codes = append(codes, p.Code)
	}
	counts.ArrivalPoints = len(codes)

	slugs := make([]string, 0, len(in.Routes))
	for i := range in.Routes {
		route := in.Routes[i].Route
		route.DestinationID, route.Position = in.DestinationID, i
		if id, ok := pointIDs[in.Routes[i].ArrivalPointCode]; ok {
			route.ArrivalPointID = &id
		}
		row := r.mapper.RouteToModel(&route)
		row.ID = ""
		if err := db.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "slug"}},
			DoUpdates: clause.AssignmentColumns([]string{"origin_city", "destination_id", "mode", "title_vi", "title_en",
				"duration_min", "departures_out", "departures_back", "price_min_vnd", "price_max_vnd", "arrival_point_id",
				"pickup_vi", "pickup_en", "pros", "cons", "provider_slugs", "note_vi", "note_en", "verified_at", "position", "updated_at"}),
		}).Create(row).Error; err != nil {
			return counts, err
		}
		slugs = append(slugs, route.Slug)
	}
	counts.Routes = len(slugs)

	del := db.Where("destination_id = ?", in.DestinationID)
	if len(slugs) > 0 {
		del = del.Where("slug NOT IN ?", slugs)
	}
	res := del.Delete(&models.IntercityRoute{})
	if res.Error != nil {
		return counts, res.Error
	}
	counts.Removed += int(res.RowsAffected)

	del = db.Where("destination_id = ?", in.DestinationID)
	if len(codes) > 0 {
		del = del.Where("code NOT IN ?", codes)
	}
	res = del.Delete(&models.TransportArrivalPoint{})
	if res.Error != nil {
		return counts, res.Error
	}
	counts.Removed += int(res.RowsAffected)

	if err := db.Where("destination_id = ?", in.DestinationID).Delete(&models.LocalTransportOption{}).Error; err != nil {
		return counts, err
	}
	if len(in.LocalOptions) > 0 {
		rows := make([]models.LocalTransportOption, 0, len(in.LocalOptions))
		for i := range in.LocalOptions {
			o := in.LocalOptions[i]
			o.DestinationID = in.DestinationID
			rows = append(rows, r.mapper.LocalOptionToModel(&o))
		}
		if err := db.Create(&rows).Error; err != nil {
			return counts, err
		}
	}
	counts.LocalOptions = len(in.LocalOptions)
	return counts, nil
}
