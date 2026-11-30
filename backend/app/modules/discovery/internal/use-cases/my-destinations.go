package usecases

import (
	"context"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

const myDestinationsLimit = 8

// "Điểm đến của bạn" (E1-S13): requested destinations are not in the homepage grid, so each signed-in traveller gets a
// list of the ones they asked for or opened. Reading or updating it never counts as a view of the destination: only
// opening a destination may lead to a Google refresh, showing the list costs nothing.

// ListMyDestinations returns the traveller's last opened requested destinations.
func (uc *DiscoveryUseCases) ListMyDestinations(ctx context.Context, userID, lang string) (dto.MyDestinationsDto, error) {
	opened, err := uc.destinations.ListOpened(ctx, userID, myDestinationsLimit)
	if err != nil {
		return dto.MyDestinationsDto{}, exceptions.ErrInternalServerError("Failed to list your destinations", err)
	}
	out := dto.MyDestinationsDto{Items: make([]dto.MyDestinationDto, 0, len(opened))}
	for i := range opened {
		out.Items = append(out.Items, dto.MyDestinationDto{
			DestinationCardDto: uc.mapper.DestinationToCard(&opened[i].Destination, entity.ParseLang(lang)),
			PrepState:          string(opened[i].PrepState),
		})
	}
	return out, nil
}

// OpenMyDestination puts a destination at the top of the traveller's list. Curated ones are already in the homepage
// grid: opening them is not recorded.
func (uc *DiscoveryUseCases) OpenMyDestination(ctx context.Context, userID, slug string) error {
	d, err := uc.publishedDestination(ctx, slug)
	if err != nil {
		return err
	}
	if !d.IsRequested() {
		return nil
	}
	if err := uc.destinations.MarkOpened(ctx, userID, d.ID, uc.now()); err != nil {
		return exceptions.ErrInternalServerError("Failed to remember the destination", err)
	}
	return nil
}

// ForgetMyDestination removes a destination from the traveller's list only; removing one that is not there is fine.
func (uc *DiscoveryUseCases) ForgetMyDestination(ctx context.Context, userID, slug string) error {
	d, err := uc.publishedDestination(ctx, slug)
	if err != nil {
		return err
	}
	if err := uc.destinations.ForgetOpened(ctx, userID, d.ID); err != nil {
		return exceptions.ErrInternalServerError("Failed to forget the destination", err)
	}
	return nil
}

// rememberRequested adds a destination the traveller just asked for. The request itself succeeded, so a failure here
// is only logged: opening the destination page adds it again.
func (uc *DiscoveryUseCases) rememberRequested(ctx context.Context, userID string, d *entity.Destination) {
	if !d.IsRequested() {
		return
	}
	if err := uc.destinations.MarkOpened(ctx, userID, d.ID, uc.now()); err != nil {
		uc.logger.Warn().Err(err).Str("destination", d.Slug).Msg("Failed to remember a requested destination")
	}
}
