package usecases

import (
	"context"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// ListVersions returns the kept itinerary versions, newest first (E2-S6 history).
func (uc *ItineraryUseCases) ListVersions(ctx context.Context, tripID string, caller Caller) (dto.VersionListDto, error) {
	a, err := uc.authorize(ctx, tripID, caller, needView)
	if err != nil {
		return dto.VersionListDto{}, err
	}
	trip := a.trip
	versions, err := uc.trips.ListVersions(ctx, trip.ID)
	if err != nil {
		return dto.VersionListDto{}, exceptions.ErrInternalServerError("Failed to load versions", err)
	}
	out := dto.VersionListDto{Items: make([]dto.VersionDto, 0, len(versions))}
	for _, v := range versions {
		count := 0
		for _, d := range v.Days {
			count += len(d.Items)
		}
		vd := dto.VersionDto{
			Version: v.Version, Reason: string(v.Reason), ItemCount: count,
			Current: v.Version == trip.ItineraryVersion, CreatedAt: v.CreatedAt,
		}
		if v.Source != nil {
			s := string(*v.Source)
			vd.Source = &s
		}
		out.Items = append(out.Items, vd)
	}
	return out, nil
}
