package usecases

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// SaveItinerary stores the traveller's edit as a new version (E2-S6): add, remove, reorder, retime, lock, custom
// items. Violations are returned as warnings; the traveller may keep them.
func (uc *ItineraryUseCases) SaveItinerary(ctx context.Context, tripID string, caller Caller, in dto.SaveItineraryDto) (dto.TripDetailDto, error) {
	a, err := uc.authorize(ctx, tripID, caller, needEdit)
	if err != nil {
		return dto.TripDetailDto{}, err
	}
	trip := a.trip
	if len(in.Days) != trip.Days {
		return dto.TripDetailDto{}, exceptions.ErrBadRequest("days must contain one entry per trip day", nil)
	}
	if in.BaseVersion != trip.ItineraryVersion {
		return dto.TripDetailDto{}, exceptions.ErrConflict("The itinerary was changed elsewhere; reload and try again", nil)
	}

	var ids []string
	for _, d := range in.Days {
		for _, it := range d.Items {
			if it.PlaceID != nil {
				ids = append(ids, *it.PlaceID)
			}
		}
	}
	if err := uc.checkItemPlaces(ctx, trip.DestinationID, ids); err != nil {
		return dto.TripDetailDto{}, err
	}
	pc, err := uc.loadReferencedContext(ctx, trip, ids)
	if err != nil {
		return dto.TripDetailDto{}, err
	}

	days, err := uc.toDays(in.Days)
	if err != nil {
		return dto.TripDetailDto{}, err
	}
	days = pc.withStay(days)
	for d := range days {
		if slices.Contains(in.ReflowDays, d) {
			days[d].Items = rules.Reflow(days[d].Items, pc.places, pc.constraints, pc.travel)
		}
		slices.SortStableFunc(days[d].Items, func(a, b entity.Item) int { return a.StartMin - b.StartMin })
	}

	err = uc.saveItinerary(ctx, domain.SaveItineraryInput{
		TripID: trip.ID, BaseVersion: in.BaseVersion, Days: days, Reason: entity.ReasonEdit,
	})
	if err != nil {
		return dto.TripDetailDto{}, err
	}
	return uc.detailFor(ctx, a, in.Lang)
}

// checkItemPlaces accepts places of the trip's destination only (hidden ones may stay: they were added earlier).
func (uc *ItineraryUseCases) checkItemPlaces(ctx context.Context, destinationID string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	found, err := uc.catalog.GetPlanningPlaces(ctx, ids)
	if err != nil {
		return exceptions.ErrInternalServerError("Failed to load places", err)
	}
	for _, id := range ids {
		if p, ok := found[id]; !ok || p.DestinationID != destinationID {
			return exceptions.ErrBadRequest("place "+id+" is not a place of this destination", nil)
		}
	}
	return nil
}

func (uc *ItineraryUseCases) toDays(in []dto.SaveDayDto) ([]entity.Day, error) {
	seen := map[string]bool{}
	days := make([]entity.Day, len(in))
	for d, day := range in {
		items := make([]entity.Item, 0, len(day.Items))
		for _, src := range day.Items {
			it := entity.Item{
				ID: src.ID, Type: entity.ItemType(src.Type), Kind: src.Kind, StartMin: src.StartMin, EndMin: src.EndMin,
				PlaceID: src.PlaceID, Title: strings.TrimSpace(src.Title),
				Note:   entity.LocalizedText{Vi: strings.TrimSpace(src.NoteVi), En: strings.TrimSpace(src.NoteEn)},
				Locked: src.Locked, CostMinVnd: src.CostMinVnd, CostMaxVnd: src.CostMaxVnd,
			}
			if _, err := uuid.Parse(it.ID); err != nil || seen[it.ID] {
				it.ID = uc.newID()
			}
			seen[it.ID] = true

			switch it.Type {
			case entity.ItemActivity:
				if it.PlaceID == nil {
					return nil, exceptions.ErrBadRequest("an activity needs a place_id; use a custom item for free text", nil)
				}
			case entity.ItemCustom:
				if it.Title == "" {
					return nil, exceptions.ErrBadRequest("a custom item needs a title", nil)
				}
			}
			if it.PlaceID == nil && src.Lat != nil && src.Lng != nil {
				it.Location = &entity.GeoPoint{Lat: *src.Lat, Lng: *src.Lng}
			}
			if it.CostMinVnd != nil && it.CostMaxVnd != nil && *it.CostMaxVnd < *it.CostMinVnd {
				it.CostMinVnd, it.CostMaxVnd = it.CostMaxVnd, it.CostMinVnd
			}
			items = append(items, it)
		}
		days[d] = entity.Day{Index: d, Items: items}
	}
	return days, nil
}
