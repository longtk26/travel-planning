// Package mapper converts between itinerary entities, GORM models and DTOs.
package mapper

import (
	"github.com/longtk26/travel-planning/backend/app/models"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/jsonb"
)

type ItineraryMapper struct{}

func NewItineraryMapper() *ItineraryMapper { return &ItineraryMapper{} }

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// blockOrDefault keeps the DB check (15–360 min) for trips created before Epic 3 set the blocks.
func blockOrDefault(v int) int {
	if v <= 0 {
		return 30
	}
	return min(max(v, 15), 360)
}

func (m *ItineraryMapper) TripToModel(t *entity.Trip) *models.Trip {
	var source *string
	if t.GeneratedSource != nil {
		s := string(*t.GeneratedSource)
		source = &s
	}
	return &models.Trip{
		ID:                  t.ID,
		DestinationID:       t.DestinationID,
		OwnerID:             t.OwnerID,
		EditTokenHash:       t.EditTokenHash,
		StartDate:           t.StartDate,
		Days:                t.Days,
		Nights:              t.Nights,
		OriginCity:          string(t.OriginCity),
		PartySize:           t.PartySize,
		BudgetLevel:         string(t.BudgetLevel),
		Pace:                string(t.Pace),
		Interests:           jsonb.Of(nonNil(t.Interests)),
		MustVisitPlaceIDs:   jsonb.Of(nonNil(t.MustVisitPlaceIDs)),
		ArriveMin:           t.ArriveMin,
		DepartMin:           t.DepartMin,
		ArriveBlockMin:      blockOrDefault(t.ArriveBlockMin),
		DepartBlockMin:      blockOrDefault(t.DepartBlockMin),
		OutboundRouteID:     t.Transport.OutboundRouteID,
		OutboundDepartMin:   t.Transport.OutboundDepartMin,
		ReturnRouteID:       t.Transport.ReturnRouteID,
		ReturnDepartMin:     t.Transport.ReturnDepartMin,
		ArrivalTransfer:     t.Transport.ArrivalTransfer,
		LocalMode:           t.Transport.LocalMode,
		StayAccommodationID: t.Stay.AccommodationID,
		StayRoomOption:      t.Stay.RoomOption,
		StayBooked:          t.Stay.Booked,
		StayActualTotalVnd:  t.Stay.ActualTotalVnd,
		Status:              string(t.Status),
		ItineraryVersion:    t.ItineraryVersion,
		GeneratedSource:     source,
		Notices:             jsonb.Of(nonNil(t.Notices)),
	}
}

func (m *ItineraryMapper) TripModelToEntity(r *models.Trip) *entity.Trip {
	t := &entity.Trip{
		ID:                r.ID,
		DestinationID:     r.DestinationID,
		OwnerID:           r.OwnerID,
		EditTokenHash:     r.EditTokenHash,
		StartDate:         r.StartDate,
		Days:              r.Days,
		Nights:            r.Nights,
		OriginCity:        entity.OriginCity(r.OriginCity),
		PartySize:         r.PartySize,
		BudgetLevel:       entity.BudgetLevel(r.BudgetLevel),
		Pace:              entity.Pace(r.Pace),
		Interests:         nonNil(r.Interests.Data),
		MustVisitPlaceIDs: nonNil(r.MustVisitPlaceIDs.Data),
		ArriveMin:         r.ArriveMin,
		DepartMin:         r.DepartMin,
		ArriveBlockMin:    r.ArriveBlockMin,
		DepartBlockMin:    r.DepartBlockMin,
		Transport: entity.TransportChoice{
			OutboundRouteID: r.OutboundRouteID, OutboundDepartMin: r.OutboundDepartMin,
			ReturnRouteID: r.ReturnRouteID, ReturnDepartMin: r.ReturnDepartMin,
			ArrivalTransfer: r.ArrivalTransfer, LocalMode: r.LocalMode,
		},
		Stay: entity.StayChoice{
			AccommodationID: r.StayAccommodationID, RoomOption: r.StayRoomOption,
			Booked: r.StayBooked, ActualTotalVnd: r.StayActualTotalVnd,
		},
		Status:           entity.TripStatus(r.Status),
		ItineraryVersion: r.ItineraryVersion,
		Notices:          nonNil(r.Notices.Data),
		CreatedAt:        r.CreatedAt,
		UpdatedAt:        r.UpdatedAt,
	}
	if r.GeneratedSource != nil {
		s := entity.GenerationSource(*r.GeneratedSource)
		t.GeneratedSource = &s
	}
	return t
}

func (m *ItineraryMapper) ItemToModel(tripID string, day, position int, it *entity.Item) models.ItineraryItem {
	row := models.ItineraryItem{
		ID:         it.ID,
		TripID:     tripID,
		DayIndex:   day,
		Position:   position,
		Type:       string(it.Type),
		Kind:       it.Kind,
		StartMin:   it.StartMin,
		EndMin:     it.EndMin,
		PlaceID:    it.PlaceID,
		Title:      it.Title,
		NoteVi:     it.Note.Vi,
		NoteEn:     it.Note.En,
		CostMinVnd: it.CostMinVnd,
		CostMaxVnd: it.CostMaxVnd,
		Locked:     it.Locked,
	}
	if it.Location != nil {
		row.Lat, row.Lng = &it.Location.Lat, &it.Location.Lng
	}
	return row
}

func (m *ItineraryMapper) ItemModelToEntity(r *models.ItineraryItem) entity.Item {
	it := entity.Item{
		ID:         r.ID,
		Type:       entity.ItemType(r.Type),
		Kind:       r.Kind,
		StartMin:   r.StartMin,
		EndMin:     r.EndMin,
		PlaceID:    r.PlaceID,
		Title:      r.Title,
		Note:       entity.LocalizedText{Vi: r.NoteVi, En: r.NoteEn},
		CostMinVnd: r.CostMinVnd,
		CostMaxVnd: r.CostMaxVnd,
		Locked:     r.Locked,
	}
	if r.Lat != nil && r.Lng != nil {
		it.Location = &entity.GeoPoint{Lat: *r.Lat, Lng: *r.Lng}
	}
	return it
}

func (m *ItineraryMapper) TemplateToModel(t *entity.Template) *models.ItineraryTemplate {
	return &models.ItineraryTemplate{
		ID:            t.ID,
		Slug:          t.Slug,
		DestinationID: t.DestinationID,
		Days:          t.Days,
		Nights:        t.Nights,
		NameVi:        t.Name.Vi,
		NameEn:        t.Name.En,
		DescriptionVi: t.Description.Vi,
		DescriptionEn: t.Description.En,
		Pace:          string(t.Pace),
		Interests:     jsonb.Of(nonNil(t.Interests)),
		Items:         jsonb.Of(nonNil(t.Items)),
		Status:        string(t.Status),
		Issues:        jsonb.Of(nonNil(t.Issues)),
	}
}

func (m *ItineraryMapper) TemplateModelToEntity(r *models.ItineraryTemplate) entity.Template {
	return entity.Template{
		ID:            r.ID,
		Slug:          r.Slug,
		DestinationID: r.DestinationID,
		Days:          r.Days,
		Nights:        r.Nights,
		Name:          entity.LocalizedText{Vi: r.NameVi, En: r.NameEn},
		Description:   entity.LocalizedText{Vi: r.DescriptionVi, En: r.DescriptionEn},
		Pace:          entity.Pace(r.Pace),
		Interests:     nonNil(r.Interests.Data),
		Items:         nonNil(r.Items.Data),
		Status:        entity.TemplateStatus(r.Status),
		Issues:        nonNil(r.Issues.Data),
		UpdatedAt:     r.UpdatedAt,
	}
}

func (m *ItineraryMapper) VersionModelToEntity(r *models.ItineraryVersion) entity.ItineraryVersion {
	v := entity.ItineraryVersion{
		TripID:    r.TripID,
		Version:   r.Version,
		Reason:    entity.VersionReason(r.Reason),
		Days:      nonNil(r.Days.Data),
		CreatedAt: r.CreatedAt,
	}
	if r.Source != nil {
		s := entity.GenerationSource(*r.Source)
		v.Source = &s
	}
	return v
}

func (m *ItineraryMapper) GenerationToModel(g *entity.GenerationLog) *models.ItineraryGeneration {
	return &models.ItineraryGeneration{
		TripID:         g.TripID,
		Source:         string(g.Source),
		TemplateSlug:   g.TemplateSlug,
		Model:          g.Model,
		Prompt:         g.Prompt,
		Response:       g.Response,
		InputTokens:    g.InputTokens,
		OutputTokens:   g.OutputTokens,
		CostUsd:        g.CostUsd,
		DurationMs:     g.DurationMs,
		RepairRounds:   g.RepairRounds,
		Accepted:       g.Accepted,
		FallbackReason: g.FallbackReason,
		Issues:         jsonb.Of(nonNil(g.Issues)),
	}
}
