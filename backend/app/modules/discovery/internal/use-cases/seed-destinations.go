package usecases

import (
	"context"
	"fmt"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
)

const defaultRadiusKm = 12

// SeedDestinations upserts destinations by slug in a single transaction (E1-S3).
func (uc *DiscoveryUseCases) SeedDestinations(ctx context.Context, seeds []dto.DestinationSeedDto) (dto.SeedResultDto, error) {
	var result dto.SeedResultDto
	err := uc.tx.Execute(ctx, func(txCtx context.Context) error {
		for i := range seeds {
			d := uc.mapper.DestinationSeedToEntity(&seeds[i])
			if d.RadiusKm <= 0 {
				d.RadiusKm = defaultRadiusKm
			}
			if d.Bounds == (entity.GeoBounds{}) {
				d.Bounds = rules.BoundsAround(d.Center, d.RadiusKm)
			}
			if err := rules.ValidateDestination(d); err != nil {
				return fmt.Errorf("destination #%d (%s): %w", i+1, d.Slug, err)
			}
			d.SearchKey = rules.DestinationSearchKey(d)

			created, err := uc.destinations.Upsert(txCtx, d)
			if err != nil {
				return fmt.Errorf("destination %s: %w", d.Slug, err)
			}
			if created {
				result.Created++
			} else {
				result.Updated++
			}
		}
		return nil
	})
	if err != nil {
		return dto.SeedResultDto{}, err
	}
	return result, nil
}
