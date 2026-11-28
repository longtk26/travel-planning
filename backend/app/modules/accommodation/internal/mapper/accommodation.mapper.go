// Package mapper converts between accommodation entities and GORM models.
package mapper

import (
	"github.com/longtk26/travel-planning/backend/app/models"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/jsonb"
)

type AccommodationMapper struct{}

func NewAccommodationMapper() *AccommodationMapper { return &AccommodationMapper{} }

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func (m *AccommodationMapper) AreaToModel(a *entity.Area) *models.AccommodationArea {
	types := make([]string, 0, len(a.Types))
	for _, t := range a.Types {
		types = append(types, string(t))
	}
	prices := a.Prices
	if prices == nil {
		prices = map[entity.BudgetTier]entity.PriceRange{}
	}
	return &models.AccommodationArea{
		ID: a.ID, DestinationID: a.DestinationID, Code: a.Code, NameVi: a.Name.Vi, NameEn: a.Name.En,
		DescriptionVi: a.Description.Vi, DescriptionEn: a.Description.En, Lat: a.Center.Lat, Lng: a.Center.Lng,
		RadiusKm: a.RadiusKm, Pros: jsonb.Of(nonNil(a.Pros)), Cons: jsonb.Of(nonNil(a.Cons)), Types: jsonb.Of(types),
		Prices: jsonb.Of(prices), Position: a.Position,
	}
}

func (m *AccommodationMapper) AreaToEntity(r *models.AccommodationArea) entity.Area {
	a := entity.Area{
		ID: r.ID, DestinationID: r.DestinationID, Code: r.Code,
		Name: entity.LocalizedText{Vi: r.NameVi, En: r.NameEn}, Description: entity.LocalizedText{Vi: r.DescriptionVi, En: r.DescriptionEn},
		Center: entity.GeoPoint{Lat: r.Lat, Lng: r.Lng}, RadiusKm: r.RadiusKm, Pros: nonNil(r.Pros.Data), Cons: nonNil(r.Cons.Data),
		Prices: r.Prices.Data, Position: r.Position,
	}
	for _, t := range r.Types.Data {
		a.Types = append(a.Types, entity.StayType(t))
	}
	return a
}

func (m *AccommodationMapper) StayToEntity(r *models.Accommodation) entity.Stay {
	s := entity.Stay{
		ID: r.ID, DestinationID: r.DestinationID, Source: entity.Source(r.Source), Type: entity.StayType(r.Type),
		GooglePlaceID: r.GooglePlaceID, Name: r.Name, Phone: r.Phone, Zalo: r.Zalo, Website: r.Website,
		CheckInMin: r.CheckInMin, CheckOutMin: r.CheckOutMin, PriceMinVnd: r.PriceMinVnd, PriceMaxVnd: r.PriceMaxVnd,
		CapacityPerUnit: r.CapacityPerUnit, WholeUnit: r.WholeUnit, Amenities: nonNil(r.Amenities.Data),
		EditorialBoost: r.EditorialBoost, Hidden: r.Hidden, VerifiedAt: r.VerifiedAt,
	}
	if sn := r.Snapshot; sn != nil {
		s.Snapshot = &entity.StaySnapshot{
			Name: sn.Name, Address: sn.Address, Phone: sn.Phone, Website: sn.Website, MapsURI: sn.MapsURI,
			Rating: sn.Rating, UserRatingCount: sn.UserRatingCount, PriceLevel: sn.PriceLevel, PrimaryType: sn.PrimaryType,
			FetchedAt: sn.FetchedAt, ExpiresAt: sn.ExpiresAt,
		}
		if sn.Lat != nil && sn.Lng != nil {
			s.Snapshot.Location = &entity.GeoPoint{Lat: *sn.Lat, Lng: *sn.Lng}
		}
	}
	return s
}

func (m *AccommodationMapper) SnapshotToModel(stayID string, s *entity.StaySnapshot) *models.AccommodationSnapshot {
	row := &models.AccommodationSnapshot{
		AccommodationID: stayID, Name: s.Name, Address: s.Address, Phone: s.Phone, Website: s.Website, MapsURI: s.MapsURI,
		Rating: s.Rating, UserRatingCount: s.UserRatingCount, PriceLevel: s.PriceLevel, PrimaryType: s.PrimaryType,
		FetchedAt: s.FetchedAt, ExpiresAt: s.ExpiresAt,
	}
	if s.Location != nil {
		row.Lat, row.Lng = &s.Location.Lat, &s.Location.Lng
	}
	return row
}
