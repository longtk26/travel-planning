package usecases

import (
	"context"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
	"github.com/longtk26/travel-planning/backend/pkg/textnorm"
)

// ListDestinations returns published and "coming soon" curated destinations, optionally filtered by a
// diacritic-insensitive name search (E1-S1). Drafts and destinations prepared on request are never listed.
func (uc *DiscoveryUseCases) ListDestinations(ctx context.Context, query dto.ListDestinationsQueryDto) (dto.DestinationListResponseDto, error) {
	lang := entity.ParseLang(query.Lang)
	items, err := uc.destinations.List(ctx, domain.DestinationFilter{
		SearchKey: textnorm.SearchKey(query.Q),
		Statuses:  []entity.DestinationStatus{entity.DestinationPublished, entity.DestinationComingSoon},
		Origins:   []entity.DestinationOrigin{entity.OriginCurated}, // requested ones are found by the lookup
	})
	if err != nil {
		return dto.DestinationListResponseDto{}, exceptions.ErrInternalServerError("Failed to list destinations", err)
	}

	cards := make([]dto.DestinationCardDto, 0, len(items))
	for i := range items {
		cards = append(cards, uc.mapper.DestinationToCard(&items[i], lang))
	}
	return dto.DestinationListResponseDto{Items: cards}, nil
}
