package usecases

import (
	"context"
	"crypto/subtle"

	"github.com/google/uuid"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

const maxListedTrips = 50

// ListMyTrips returns the trips whose edit tokens the browser holds (trip id → token, from cookies).
func (uc *ItineraryUseCases) ListMyTrips(ctx context.Context, tokens map[string]string, lang string) (dto.TripListDto, error) {
	out := dto.TripListDto{Items: []dto.TripCardDto{}}
	ids := make([]string, 0, len(tokens))
	for id := range tokens {
		if _, err := uuid.Parse(id); err == nil && len(ids) < maxListedTrips {
			ids = append(ids, id)
		}
	}
	trips, err := uc.trips.FindByIDs(ctx, ids)
	if err != nil {
		return out, exceptions.ErrInternalServerError("Failed to load trips", err)
	}
	names := map[string]dto.DestinationRefDto{}
	for i := range trips {
		t := &trips[i]
		if subtle.ConstantTimeCompare([]byte(hashToken(tokens[t.ID])), []byte(t.EditTokenHash)) != 1 {
			continue
		}
		ref, ok := names[t.DestinationID]
		if !ok {
			d, err := uc.catalog.FindPlanningDestinationByID(ctx, t.DestinationID)
			if err != nil {
				continue // destination unpublished since: hide the trip
			}
			ref = destinationRef(&planningContext{destination: d}, normLang(lang))
			names[t.DestinationID] = ref
		}
		out.Items = append(out.Items, dto.TripCardDto{
			ID: t.ID, Destination: ref, StartDate: t.StartDate.Format("2006-01-02"), Days: t.Days, Nights: t.Nights,
			PartySize: t.PartySize, Status: string(t.Status), UpdatedAt: t.UpdatedAt,
		})
	}
	return out, nil
}
