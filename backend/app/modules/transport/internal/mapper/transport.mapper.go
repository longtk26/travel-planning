// Package mapper converts between transport entities and GORM models.
package mapper

import (
	"slices"

	"github.com/longtk26/travel-planning/backend/app/models"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/jsonb"
)

type TransportMapper struct{}

func NewTransportMapper() *TransportMapper { return &TransportMapper{} }

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (m *TransportMapper) ProfileToModel(p *entity.Profile) *models.DestinationTransportProfile {
	return &models.DestinationTransportProfile{
		DestinationID: p.DestinationID, Warnings: jsonb.Of(nonNil(p.Warnings)), RainyMonths: jsonb.Of(nonNil(p.RainyMonths)),
		WalkableCenter: p.WalkableCenter, ProviderSlugs: jsonb.Of(nonNil(p.ProviderSlugs)), NoteVi: p.Note.Vi, NoteEn: p.Note.En,
	}
}

func (m *TransportMapper) ProfileToEntity(r *models.DestinationTransportProfile) *entity.Profile {
	return &entity.Profile{
		DestinationID: r.DestinationID, Warnings: nonNil(r.Warnings.Data), RainyMonths: nonNil(r.RainyMonths.Data),
		WalkableCenter: r.WalkableCenter, ProviderSlugs: nonNil(r.ProviderSlugs.Data),
		Note: entity.LocalizedText{Vi: r.NoteVi, En: r.NoteEn},
	}
}

func (m *TransportMapper) ArrivalPointToModel(p *entity.ArrivalPoint) *models.TransportArrivalPoint {
	return &models.TransportArrivalPoint{
		ID: p.ID, DestinationID: p.DestinationID, Code: p.Code, Kind: string(p.Kind), NameVi: p.Name.Vi, NameEn: p.Name.En,
		Lat: p.Location.Lat, Lng: p.Location.Lng, Transfers: jsonb.Of(nonNil(p.Transfers)), Position: p.Position,
	}
}

func (m *TransportMapper) ArrivalPointToEntity(r *models.TransportArrivalPoint) entity.ArrivalPoint {
	return entity.ArrivalPoint{
		ID: r.ID, DestinationID: r.DestinationID, Code: r.Code, Kind: entity.ArrivalKind(r.Kind),
		Name: entity.LocalizedText{Vi: r.NameVi, En: r.NameEn}, Location: entity.GeoPoint{Lat: r.Lat, Lng: r.Lng},
		Transfers: nonNil(r.Transfers.Data), Position: r.Position,
	}
}

func (m *TransportMapper) RouteToModel(r *entity.IntercityRoute) *models.IntercityRoute {
	return &models.IntercityRoute{
		ID: r.ID, Slug: r.Slug, OriginCity: r.Origin, DestinationID: r.DestinationID, Mode: string(r.Mode),
		TitleVi: r.Title.Vi, TitleEn: r.Title.En, DurationMin: r.DurationMin,
		DeparturesOut: jsonb.Of(nonNil(r.DeparturesOut)), DeparturesBack: jsonb.Of(nonNil(r.DeparturesBack)),
		PriceMinVnd: r.PriceMinVnd, PriceMaxVnd: r.PriceMaxVnd, ArrivalPointID: r.ArrivalPointID,
		PickupVi: r.Pickup.Vi, PickupEn: r.Pickup.En, Pros: jsonb.Of(nonNil(r.Pros)), Cons: jsonb.Of(nonNil(r.Cons)),
		ProviderSlugs: jsonb.Of(nonNil(r.ProviderSlugs)), NoteVi: r.Note.Vi, NoteEn: r.Note.En,
		VerifiedAt: r.VerifiedAt, Position: r.Position,
	}
}

func (m *TransportMapper) RouteToEntity(r *models.IntercityRoute) entity.IntercityRoute {
	return entity.IntercityRoute{
		ID: r.ID, Slug: r.Slug, Origin: r.OriginCity, DestinationID: r.DestinationID, Mode: entity.IntercityMode(r.Mode),
		Title: entity.LocalizedText{Vi: r.TitleVi, En: r.TitleEn}, DurationMin: r.DurationMin,
		DeparturesOut: nonNil(r.DeparturesOut.Data), DeparturesBack: nonNil(r.DeparturesBack.Data),
		PriceMinVnd: r.PriceMinVnd, PriceMaxVnd: r.PriceMaxVnd, ArrivalPointID: r.ArrivalPointID,
		Pickup: entity.LocalizedText{Vi: r.PickupVi, En: r.PickupEn}, Pros: nonNil(r.Pros.Data), Cons: nonNil(r.Cons.Data),
		ProviderSlugs: nonNil(r.ProviderSlugs.Data), Note: entity.LocalizedText{Vi: r.NoteVi, En: r.NoteEn},
		Position: r.Position, Verification: entity.Verification{VerifiedAt: r.VerifiedAt},
	}
}

func (m *TransportMapper) LocalOptionToModel(o *entity.LocalOption) models.LocalTransportOption {
	return models.LocalTransportOption{
		DestinationID: o.DestinationID, Mode: string(o.Mode), Vehicle: string(o.Vehicle), PriceUnit: string(o.PriceUnit),
		PriceMinVnd: o.PriceMinVnd, PriceMaxVnd: o.PriceMaxVnd, MinFareVnd: o.MinFareVnd,
		Requirements: jsonb.Of(nonNil(o.Requirements)), NoteVi: o.Note.Vi, NoteEn: o.Note.En, VerifiedAt: o.VerifiedAt,
	}
}

func (m *TransportMapper) LocalOptionToEntity(r *models.LocalTransportOption) entity.LocalOption {
	return entity.LocalOption{
		DestinationID: r.DestinationID, Mode: entity.LocalMode(r.Mode), Vehicle: entity.Vehicle(r.Vehicle),
		PriceUnit: entity.PriceUnit(r.PriceUnit), PriceMinVnd: r.PriceMinVnd, PriceMaxVnd: r.PriceMaxVnd,
		MinFareVnd: r.MinFareVnd, Requirements: nonNil(r.Requirements.Data),
		Note: entity.LocalizedText{Vi: r.NoteVi, En: r.NoteEn}, Verification: entity.Verification{VerifiedAt: r.VerifiedAt},
	}
}

func (m *TransportMapper) ProviderToModel(p *entity.Provider) *models.TransportProvider {
	return &models.TransportProvider{
		ID: p.ID, Slug: strPtr(p.Slug), DestinationID: p.DestinationID, Source: string(p.Source), Type: string(p.Type),
		Name: p.Name, Phone: p.Phone, Zalo: p.Zalo, Website: p.Website, BookingURL: p.BookingURL, AppURL: p.AppURL,
		IOSStoreURL: p.IOSStoreURL, AndroidStoreURL: p.AndroidStoreURL, GooglePlaceID: p.GooglePlaceID,
		DeliversToHotel: p.DeliversToHotel, DepositVi: p.Deposit.Vi, DepositEn: p.Deposit.En,
		PriceMinVnd: p.PriceMinVnd, PriceMaxVnd: p.PriceMaxVnd, PriceUnit: string(p.PriceUnit),
		NoteVi: p.Note.Vi, NoteEn: p.Note.En, Verified: p.Verified, VerifiedAt: p.VerifiedAt, Hidden: p.Hidden,
	}
}

func (m *TransportMapper) ProviderToEntity(r *models.TransportProvider) entity.Provider {
	p := entity.Provider{
		ID: r.ID, DestinationID: r.DestinationID, Source: entity.ProviderSource(r.Source), Type: entity.ProviderType(r.Type),
		Name: r.Name, Phone: r.Phone, Zalo: r.Zalo, Website: r.Website, BookingURL: r.BookingURL, AppURL: r.AppURL,
		IOSStoreURL: r.IOSStoreURL, AndroidStoreURL: r.AndroidStoreURL, GooglePlaceID: r.GooglePlaceID,
		DeliversToHotel: r.DeliversToHotel, Deposit: entity.LocalizedText{Vi: r.DepositVi, En: r.DepositEn},
		PriceMinVnd: r.PriceMinVnd, PriceMaxVnd: r.PriceMaxVnd, PriceUnit: entity.PriceUnit(r.PriceUnit),
		Note: entity.LocalizedText{Vi: r.NoteVi, En: r.NoteEn}, Verified: r.Verified, Hidden: r.Hidden,
		Verification: entity.Verification{VerifiedAt: r.VerifiedAt},
	}
	if r.Slug != nil {
		p.Slug = *r.Slug
	}
	if s := r.Snapshot; s != nil {
		p.Snapshot = &entity.ProviderSnapshot{
			Name: s.Name, Address: s.Address, Phone: s.Phone, Website: s.Website, MapsURI: s.MapsURI,
			Rating: s.Rating, UserRatingCount: s.UserRatingCount, FetchedAt: s.FetchedAt, ExpiresAt: s.ExpiresAt,
		}
	}
	return p
}

// SortByPosition keeps curated order stable.
func SortByPosition[T any](items []T, pos func(T) int) {
	slices.SortStableFunc(items, func(a, b T) int { return pos(a) - pos(b) })
}
