package usecases

import (
	"context"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// GetDestinationOverview returns the overview page data with the top 10 eligible places (E1-S2).
func (uc *DiscoveryUseCases) GetDestinationOverview(ctx context.Context, slug, lang string) (dto.DestinationOverviewDto, error) {
	d, err := uc.publishedDestination(ctx, slug)
	if err != nil {
		return dto.DestinationOverviewDto{}, err
	}

	now := uc.now()
	top, _, err := uc.places.List(ctx, domain.PlaceListFilter{
		DestinationID: d.ID,
		EligibleOnly:  true,
		Sort:          domain.SortByScore,
		Limit:         topPlacesLimit,
		Now:           now,
	})
	if err != nil {
		return dto.DestinationOverviewDto{}, exceptions.ErrInternalServerError("Failed to load top places", err)
	}

	return uc.mapper.DestinationToOverview(d, entity.ParseLang(lang), uc.placeCards(top, now, nil)), nil
}
