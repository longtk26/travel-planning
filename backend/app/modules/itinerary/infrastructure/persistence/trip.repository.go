package persistence

import (
	"context"
	"errors"

	"github.com/longtk26/travel-planning/backend/app/models"
	"github.com/longtk26/travel-planning/backend/app/modules/database"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/internal/mapper"
	"github.com/longtk26/travel-planning/backend/pkg/jsonb"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

var _ domain.ITripRepository = (*TripRepository)(nil)

type TripRepository struct {
	db     *gorm.DB
	mapper *mapper.ItineraryMapper
	logger zerolog.Logger
}

func NewTripRepository(db *gorm.DB, m *mapper.ItineraryMapper, logger zerolog.Logger) domain.ITripRepository {
	return &TripRepository{db: db, mapper: m, logger: logger}
}

func (r *TripRepository) conn(ctx context.Context) *gorm.DB {
	return database.GetDBFromContext(ctx, r.db).WithContext(ctx)
}

func notFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ErrNotFound
	}
	return err
}

func (r *TripRepository) Create(ctx context.Context, trip *entity.Trip) error {
	row := r.mapper.TripToModel(trip)
	if err := r.conn(ctx).Create(row).Error; err != nil {
		return err
	}
	trip.CreatedAt, trip.UpdatedAt = row.CreatedAt, row.UpdatedAt
	return nil
}

func (r *TripRepository) FindByID(ctx context.Context, id string) (*entity.Trip, error) {
	var row models.Trip
	if err := r.conn(ctx).Where("id = ?", id).First(&row).Error; err != nil {
		return nil, notFound(err)
	}
	return r.mapper.TripModelToEntity(&row), nil
}

func (r *TripRepository) FindByIDs(ctx context.Context, ids []string) ([]entity.Trip, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []models.Trip
	if err := r.conn(ctx).Where("id IN ?", ids).Order("updated_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]entity.Trip, 0, len(rows))
	for i := range rows {
		out = append(out, *r.mapper.TripModelToEntity(&rows[i]))
	}
	return out, nil
}

func (r *TripRepository) UpdateSettings(ctx context.Context, trip *entity.Trip) error {
	row := r.mapper.TripToModel(trip)
	return r.conn(ctx).Model(&models.Trip{}).Where("id = ?", trip.ID).Updates(map[string]any{
		"start_date":            row.StartDate,
		"origin_city":           row.OriginCity,
		"party_size":            row.PartySize,
		"budget_level":          row.BudgetLevel,
		"pace":                  row.Pace,
		"interests":             row.Interests,
		"must_visit_place_ids":  row.MustVisitPlaceIDs,
		"arrive_min":            row.ArriveMin,
		"depart_min":            row.DepartMin,
		"arrive_block_min":      row.ArriveBlockMin,
		"depart_block_min":      row.DepartBlockMin,
		"outbound_route_id":     row.OutboundRouteID,
		"outbound_depart_min":   row.OutboundDepartMin,
		"return_route_id":       row.ReturnRouteID,
		"return_depart_min":     row.ReturnDepartMin,
		"arrival_transfer":      row.ArrivalTransfer,
		"local_mode":            row.LocalMode,
		"stay_accommodation_id": row.StayAccommodationID,
		"stay_room_option":      row.StayRoomOption,
		"stay_booked":           row.StayBooked,
		"stay_actual_total_vnd": row.StayActualTotalVnd,
		"updated_at":            gorm.Expr("now()"),
	}).Error
}

func (r *TripRepository) GetItinerary(ctx context.Context, trip *entity.Trip) (*entity.Itinerary, error) {
	var rows []models.ItineraryItem
	err := r.conn(ctx).Where("trip_id = ?", trip.ID).Order("day_index, position").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	it := &entity.Itinerary{TripID: trip.ID, Version: trip.ItineraryVersion, Days: make([]entity.Day, trip.Days)}
	for d := range it.Days {
		it.Days[d] = entity.Day{Index: d, Items: []entity.Item{}}
	}
	for i := range rows {
		if d := rows[i].DayIndex; d < len(it.Days) {
			it.Days[d].Items = append(it.Days[d].Items, r.mapper.ItemModelToEntity(&rows[i]))
		}
	}
	return it, nil
}

func (r *TripRepository) SaveItinerary(ctx context.Context, in domain.SaveItineraryInput) (int, error) {
	db := r.conn(ctx)

	updates := map[string]any{
		"itinerary_version": gorm.Expr("itinerary_version + 1"),
		"status":            string(entity.TripPlanned),
		"updated_at":        gorm.Expr("now()"),
	}
	if in.Source != nil {
		updates["generated_source"] = string(*in.Source)
	}
	if in.Notices != nil {
		updates["notices"] = jsonb.Of(in.Notices)
	}
	res := db.Model(&models.Trip{}).Where("id = ? AND itinerary_version = ?", in.TripID, in.BaseVersion).Updates(updates)
	if res.Error != nil {
		return 0, res.Error
	}
	if res.RowsAffected == 0 {
		return 0, domain.ErrVersionConflict
	}
	version := in.BaseVersion + 1

	if err := db.Where("trip_id = ?", in.TripID).Delete(&models.ItineraryItem{}).Error; err != nil {
		return 0, err
	}
	var rows []models.ItineraryItem
	for _, day := range in.Days {
		for pos := range day.Items {
			rows = append(rows, r.mapper.ItemToModel(in.TripID, day.Index, pos, &day.Items[pos]))
		}
	}
	if len(rows) > 0 {
		if err := db.CreateInBatches(rows, 200).Error; err != nil {
			return 0, err
		}
	}

	v := models.ItineraryVersion{TripID: in.TripID, Version: version, Reason: string(in.Reason), Days: jsonb.Of(in.Days)}
	if in.Source != nil {
		s := string(*in.Source)
		v.Source = &s
	}
	if err := db.Create(&v).Error; err != nil {
		return 0, err
	}
	if in.KeepVersions > 0 {
		err := db.Where("trip_id = ? AND version <= ?", in.TripID, version-in.KeepVersions).
			Delete(&models.ItineraryVersion{}).Error
		if err != nil {
			return 0, err
		}
	}
	return version, nil
}

func (r *TripRepository) ListVersions(ctx context.Context, tripID string) ([]entity.ItineraryVersion, error) {
	var rows []models.ItineraryVersion
	if err := r.conn(ctx).Where("trip_id = ?", tripID).Order("version DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]entity.ItineraryVersion, 0, len(rows))
	for i := range rows {
		out = append(out, r.mapper.VersionModelToEntity(&rows[i]))
	}
	return out, nil
}

func (r *TripRepository) FindVersion(ctx context.Context, tripID string, version int) (*entity.ItineraryVersion, error) {
	var row models.ItineraryVersion
	if err := r.conn(ctx).Where("trip_id = ? AND version = ?", tripID, version).First(&row).Error; err != nil {
		return nil, notFound(err)
	}
	v := r.mapper.VersionModelToEntity(&row)
	return &v, nil
}

func (r *TripRepository) ClaimOwner(ctx context.Context, tripID, userID string) (bool, error) {
	res := r.conn(ctx).Model(&models.Trip{}).Where("id = ? AND owner_id IS NULL", tripID).
		Updates(map[string]any{"owner_id": userID, "updated_at": gorm.Expr("now()")})
	return res.RowsAffected == 1, res.Error
}

func (r *TripRepository) SetOwner(ctx context.Context, tripID, userID string) error {
	return r.conn(ctx).Model(&models.Trip{}).Where("id = ?", tripID).
		Updates(map[string]any{"owner_id": userID, "updated_at": gorm.Expr("now()")}).Error
}

func (r *TripRepository) TripIDsOwnedBy(ctx context.Context, userID string) ([]string, error) {
	var ids []string
	err := r.conn(ctx).Model(&models.Trip{}).Where("owner_id = ?", userID).Pluck("id", &ids).Error
	return ids, err
}
