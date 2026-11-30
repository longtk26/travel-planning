package usecases

import (
	"context"
	"errors"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

const (
	topPlacesCandidates  = 60
	topPlacesPerCategory = 3
)

// GetDestinationOverview returns the overview page data with the top 10 eligible places (E1-S2),
// spread across categories (at most 3 each) so one highly rated category cannot fill the list.
func (uc *DiscoveryUseCases) GetDestinationOverview(ctx context.Context, slug, lang string) (dto.DestinationOverviewDto, error) {
	d, err := uc.publishedDestination(ctx, slug)
	if err != nil {
		return dto.DestinationOverviewDto{}, err
	}

	now := uc.now()
	candidates, _, err := uc.places.List(ctx, domain.PlaceListFilter{
		DestinationID: d.ID,
		EligibleOnly:  true,
		Sort:          domain.SortByScore,
		Limit:         topPlacesCandidates,
		Now:           now,
	})
	if err != nil {
		return dto.DestinationOverviewDto{}, exceptions.ErrInternalServerError("Failed to load top places", err)
	}
	_, total, err := uc.places.List(ctx, domain.PlaceListFilter{DestinationID: d.ID, Limit: 1, Now: now})
	if err != nil {
		return dto.DestinationOverviewDto{}, exceptions.ErrInternalServerError("Failed to count places", err)
	}

	top := rules.DiversifyTop(candidates, topPlacesLimit, topPlacesPerCategory)
	overview := uc.mapper.DestinationToOverview(d, entity.ParseLang(lang), uc.placeCards(d, top, now, nil))
	overview.PlaceCount = int(total)
	if d.IsRequested() {
		if err := uc.requestedOverview(ctx, d.ID, &overview); err != nil {
			return dto.DestinationOverviewDto{}, exceptions.ErrInternalServerError("Failed to load the destination request", err)
		}
	}
	return overview, nil
}

// requestedOverview adds the preparation state of a destination prepared on request, and notes that it was viewed so
// the preparer refreshes its places when they get old (requested destinations are refreshed on use, not on a schedule).
func (uc *DiscoveryUseCases) requestedOverview(ctx context.Context, destinationID string, overview *dto.DestinationOverviewDto) error {
	req, err := uc.destinations.FindRequest(ctx, destinationID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	overview.PrepState, overview.PrepError, overview.PlaceID = string(req.PrepState), req.PrepError, req.GooglePlaceID
	now := uc.now()
	if req.LastViewedAt == nil || now.Sub(*req.LastViewedAt) > viewedTouchInterval {
		if err := uc.destinations.TouchRequestViewed(ctx, destinationID, now); err != nil {
			uc.logger.Warn().Err(err).Msg("Failed to record a destination view")
		}
	}
	return nil
}
