package usecases

import (
	"context"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
)

// GetPlaceDetail returns a place's detail page data (E1-S7).
func (uc *DiscoveryUseCases) GetPlaceDetail(ctx context.Context, placeID, lang string) (dto.PlaceDetailDto, error) {
	p, d, err := uc.visiblePlace(ctx, placeID)
	if err != nil {
		return dto.PlaceDetailDto{}, err
	}

	now := uc.now()
	var openNow *bool
	if p.Snapshot != nil {
		openNow = rules.IsOpenNow(p.Snapshot.OpeningHours, now, rules.Location(d, now))
	}
	return uc.mapper.PlaceToDetail(p, d, entity.ParseLang(lang), openNow), nil
}
