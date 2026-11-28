package usecases

import (
	"context"
	"errors"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// RestoreVersion makes an earlier version current again, as a new version (undo = restore current - 1).
func (uc *ItineraryUseCases) RestoreVersion(ctx context.Context, tripID string, caller Caller, version int, lang string) (dto.TripDetailDto, error) {
	a, err := uc.authorize(ctx, tripID, caller, needEdit)
	if err != nil {
		return dto.TripDetailDto{}, err
	}
	trip := a.trip
	if version == trip.ItineraryVersion {
		return uc.detailFor(ctx, a, lang)
	}
	v, err := uc.trips.FindVersion(ctx, trip.ID, version)
	if errors.Is(err, domain.ErrNotFound) {
		return dto.TripDetailDto{}, exceptions.ErrNotFound("Version not found (only the last versions are kept)", err)
	}
	if err != nil {
		return dto.TripDetailDto{}, exceptions.ErrInternalServerError("Failed to load version", err)
	}
	days := make([]entity.Day, trip.Days)
	for i := range days {
		days[i] = entity.Day{Index: i, Items: []entity.Item{}}
	}
	for _, d := range v.Days {
		if d.Index < trip.Days {
			days[d.Index].Items = d.Items
		}
	}
	err = uc.saveItinerary(ctx, domain.SaveItineraryInput{
		TripID: trip.ID, BaseVersion: trip.ItineraryVersion, Days: days, Reason: entity.ReasonRestore,
	})
	if err != nil {
		return dto.TripDetailDto{}, err
	}
	return uc.detailFor(ctx, a, lang)
}
