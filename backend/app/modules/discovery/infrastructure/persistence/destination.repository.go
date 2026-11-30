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
	"github.com/longtk26/travel-planning/backend/pkg/jsonb"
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

const destinationsWithPlaceCount = "destinations.*, (SELECT count(*) FROM places p WHERE p.destination_id = destinations.id AND p.hidden = false) AS place_count"

func (r *DestinationRepository) List(ctx context.Context, filter domain.DestinationFilter) ([]entity.Destination, error) {
	q := r.conn(ctx).Model(&models.Destination{}).Select(destinationsWithPlaceCount)
	if len(filter.Statuses) > 0 {
		q = q.Where("status IN ?", filter.Statuses)
	}
	if len(filter.Origins) > 0 {
		q = q.Where("origin IN ?", filter.Origins)
	}
	if filter.ReadyOnly {
		q = q.Where("NOT EXISTS (SELECT 1 FROM destination_requests r WHERE r.destination_id = destinations.id AND r.prep_state <> 'ready')")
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
			"budget_per_day_min_vnd", "budget_per_day_max_vnd", "status", "origin", "country_code", "time_zone",
			"search_key", "sort_order", "updated_at",
		}),
	}).Create(&model).Error
	return created, err
}

func (r *DestinationRepository) MarkPlacesDiscovered(ctx context.Context, destinationID string, at time.Time) error {
	return r.conn(ctx).Model(&models.Destination{}).Where("id = ?", destinationID).
		Update("places_discovered_at", at).Error
}

func (r *DestinationRepository) SetGoogleTimeZone(ctx context.Context, destinationID, zone string, fetched, expires time.Time) error {
	return r.conn(ctx).Model(&models.Destination{}).Where("id = ?", destinationID).Updates(map[string]any{
		"google_time_zone": zone, "google_time_zone_fetched_at": fetched, "google_time_zone_expires_at": expires,
		"updated_at": gorm.Expr("now()"),
	}).Error
}

func (r *DestinationRepository) PurgeGoogleTimeZones(ctx context.Context, now time.Time) error {
	return r.conn(ctx).Model(&models.Destination{}).Where("google_time_zone <> '' AND google_time_zone_expires_at <= ?", now).
		Updates(map[string]any{"google_time_zone": "", "google_time_zone_fetched_at": nil, "google_time_zone_expires_at": nil}).Error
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

// Destinations on request.

func (r *DestinationRepository) CreateRequested(ctx context.Context, d *entity.Destination, req *entity.DestinationRequest) error {
	if d.ID == "" {
		d.ID = uuid.NewString()
	}
	model := r.mapper.DestinationEntityToModel(d)
	if err := r.conn(ctx).Create(&model).Error; err != nil {
		return err
	}
	req.DestinationID = d.ID
	row := requestModel(req)
	return r.conn(ctx).Create(&row).Error
}

func requestModel(req *entity.DestinationRequest) models.DestinationRequest {
	return models.DestinationRequest{
		DestinationID: req.DestinationID, GooglePlaceID: req.GooglePlaceID, PrepState: string(req.PrepState),
		PrepError: req.PrepError, PrepStartedAt: req.PrepStartedAt, GeoFetchedAt: req.GeoFetchedAt,
		GeoExpiresAt: req.GeoExpiresAt, RequestedBy: req.RequestedBy, LastViewedAt: req.LastViewedAt,
	}
}

func requestEntity(m *models.DestinationRequest) *entity.DestinationRequest {
	return &entity.DestinationRequest{
		DestinationID: m.DestinationID, GooglePlaceID: m.GooglePlaceID, PrepState: entity.PrepState(m.PrepState),
		PrepError: m.PrepError, PrepStartedAt: m.PrepStartedAt, GeoFetchedAt: m.GeoFetchedAt, GeoExpiresAt: m.GeoExpiresAt,
		RequestedBy: m.RequestedBy, LastViewedAt: m.LastViewedAt, CreatedAt: m.CreatedAt,
	}
}

func (r *DestinationRepository) findRequest(ctx context.Context, where string, arg any) (*entity.DestinationRequest, error) {
	var row models.DestinationRequest
	err := r.conn(ctx).Where(where, arg).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return requestEntity(&row), nil
}

func (r *DestinationRepository) FindRequest(ctx context.Context, destinationID string) (*entity.DestinationRequest, error) {
	return r.findRequest(ctx, "destination_id = ?", destinationID)
}

func (r *DestinationRepository) FindRequestByPlace(ctx context.Context, googlePlaceID string) (*entity.DestinationRequest, error) {
	return r.findRequest(ctx, "google_place_id = ?", googlePlaceID)
}

func (r *DestinationRepository) UpdateRequest(ctx context.Context, req *entity.DestinationRequest) error {
	return r.conn(ctx).Model(&models.DestinationRequest{}).Where("destination_id = ?", req.DestinationID).Updates(map[string]any{
		"prep_state": string(req.PrepState), "prep_error": req.PrepError, "prep_started_at": req.PrepStartedAt,
		"updated_at": gorm.Expr("now()"),
	}).Error
}

func (r *DestinationRepository) TouchRequestViewed(ctx context.Context, destinationID string, at time.Time) error {
	return r.conn(ctx).Model(&models.DestinationRequest{}).Where("destination_id = ?", destinationID).
		UpdateColumn("last_viewed_at", at).Error
}

func (r *DestinationRepository) UpdateGeometry(ctx context.Context, destinationID string, center entity.GeoPoint, b entity.GeoBounds, radiusKm float64, fetched, expires time.Time) error {
	return r.conn(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&models.Destination{}).Where("id = ?", destinationID).Updates(map[string]any{
			"center_lat": center.Lat, "center_lng": center.Lng, "radius_km": radiusKm,
			"bounds_low_lat": b.Low.Lat, "bounds_low_lng": b.Low.Lng, "bounds_high_lat": b.High.Lat, "bounds_high_lng": b.High.Lng,
			"updated_at": gorm.Expr("now()"),
		}).Error
		if err != nil {
			return err
		}
		return tx.Model(&models.DestinationRequest{}).Where("destination_id = ?", destinationID).Updates(map[string]any{
			"geo_fetched_at": fetched, "geo_expires_at": expires, "updated_at": gorm.Expr("now()"),
		}).Error
	})
}

func (r *DestinationRepository) ClaimRequest(ctx context.Context, now, staleBefore, viewedAfter time.Time) (*entity.DestinationRequest, error) {
	var rows []models.DestinationRequest
	err := r.conn(ctx).Raw(`
		UPDATE destination_requests r
		SET prep_state = CASE WHEN r.prep_state = 'ready' THEN 'ready' ELSE 'running' END,
		    prep_started_at = ?, updated_at = now()
		WHERE r.destination_id = (
			SELECT q.destination_id FROM destination_requests q
			JOIN destinations d ON d.id = q.destination_id
			WHERE q.prep_state = 'queued'
			   OR (q.prep_state = 'running' AND q.prep_started_at < ?::timestamptz - INTERVAL '10 minutes')
			   OR (q.prep_state = 'ready' AND d.places_discovered_at < ? AND q.last_viewed_at > ?
			       AND (q.prep_started_at IS NULL OR q.prep_started_at < ?::timestamptz - INTERVAL '1 hour'))
			ORDER BY CASE q.prep_state WHEN 'queued' THEN 0 WHEN 'running' THEN 1 ELSE 2 END, q.created_at
			LIMIT 1
			FOR UPDATE OF q SKIP LOCKED
		)
		RETURNING r.*`, now, now, staleBefore, viewedAfter, now).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return requestEntity(&rows[0]), nil
}

func (r *DestinationRepository) GeoDue(ctx context.Context, before time.Time, limit int) ([]entity.DestinationRequest, error) {
	var rows []models.DestinationRequest
	if err := r.conn(ctx).Where("geo_expires_at < ?", before).Order("geo_expires_at").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]entity.DestinationRequest, 0, len(rows))
	for i := range rows {
		out = append(out, *requestEntity(&rows[i]))
	}
	return out, nil
}

func (r *DestinationRepository) CountRequestsSince(ctx context.Context, since time.Time) (int64, error) {
	var n int64
	err := r.conn(ctx).Model(&models.DestinationRequest{}).Where("created_at >= ?", since).Count(&n).Error
	return n, err
}

func (r *DestinationRepository) CountUserRequestsSince(ctx context.Context, userID string, since time.Time) (int64, error) {
	var n int64
	err := r.conn(ctx).Model(&models.DestinationRequest{}).Where("requested_by = ? AND created_at >= ?", userID, since).Count(&n).Error
	return n, err
}

func (r *DestinationRepository) MarkOpened(ctx context.Context, userID, destinationID string, at time.Time) error {
	row := models.UserDestination{UserID: userID, DestinationID: destinationID, OpenedAt: at}
	return r.conn(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "destination_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"opened_at"}),
	}).Create(&row).Error
}

func (r *DestinationRepository) ForgetOpened(ctx context.Context, userID, destinationID string) error {
	return r.conn(ctx).Where("user_id = ? AND destination_id = ?", userID, destinationID).Delete(&models.UserDestination{}).Error
}

func (r *DestinationRepository) ListOpened(ctx context.Context, userID string, limit int) ([]entity.OpenedDestination, error) {
	var rows []struct {
		models.Destination `gorm:"embedded"`
		PrepState          string
	}
	err := r.conn(ctx).Table("user_destinations u").
		Select(destinationsWithPlaceCount+", q.prep_state").
		Joins("JOIN destinations ON destinations.id = u.destination_id").
		Joins("JOIN destination_requests q ON q.destination_id = destinations.id").
		Where("u.user_id = ? AND destinations.status = ? AND destinations.origin = ?", userID, entity.DestinationPublished, entity.OriginRequested).
		Order("u.opened_at DESC, destinations.id").Limit(limit).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]entity.OpenedDestination, 0, len(rows))
	for i := range rows {
		out = append(out, entity.OpenedDestination{
			Destination: *r.mapper.DestinationModelToEntity(&rows[i].Destination), PrepState: entity.PrepState(rows[i].PrepState),
		})
	}
	return out, nil
}

func geocodeEntity(m *models.GeocodeCache) *entity.GeocodedArea {
	return &entity.GeocodedArea{
		QueryKey: m.QueryKey, Found: m.Found, GooglePlaceID: m.GooglePlaceID, Name: m.Name, Province: m.Province, CountryCode: m.CountryCode,
		Types: m.Types.Data, Center: entity.GeoPoint{Lat: m.Lat, Lng: m.Lng},
		Viewport:  entity.GeoBounds{Low: entity.GeoPoint{Lat: m.LowLat, Lng: m.LowLng}, High: entity.GeoPoint{Lat: m.HighLat, Lng: m.HighLng}},
		FetchedAt: m.FetchedAt, ExpiresAt: m.ExpiresAt,
	}
}

func (r *DestinationRepository) FindGeocode(ctx context.Context, queryKey string, now time.Time) (*entity.GeocodedArea, error) {
	var row models.GeocodeCache
	err := r.conn(ctx).Where("query_key = ? AND expires_at > ?", queryKey, now).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return geocodeEntity(&row), nil
}

func (r *DestinationRepository) FindGeocodeByPlace(ctx context.Context, googlePlaceID string, now time.Time) (*entity.GeocodedArea, error) {
	var row models.GeocodeCache
	err := r.conn(ctx).Where("found AND google_place_id = ? AND expires_at > ?", googlePlaceID, now).Order("fetched_at DESC").First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return geocodeEntity(&row), nil
}

func (r *DestinationRepository) SaveGeocode(ctx context.Context, a *entity.GeocodedArea) error {
	row := models.GeocodeCache{
		QueryKey: a.QueryKey, Found: a.Found, GooglePlaceID: a.GooglePlaceID, Name: a.Name, Province: a.Province, CountryCode: a.CountryCode,
		Types: jsonb.Of(append([]string{}, a.Types...)), Lat: a.Center.Lat, Lng: a.Center.Lng,
		LowLat: a.Viewport.Low.Lat, LowLng: a.Viewport.Low.Lng, HighLat: a.Viewport.High.Lat, HighLng: a.Viewport.High.Lng,
		FetchedAt: a.FetchedAt, ExpiresAt: a.ExpiresAt,
	}
	return r.conn(ctx).Clauses(clause.OnConflict{UpdateAll: true}).Create(&row).Error
}

func (r *DestinationRepository) PurgeGeocodes(ctx context.Context, now time.Time) error {
	return r.conn(ctx).Where("expires_at <= ?", now).Delete(&models.GeocodeCache{}).Error
}
