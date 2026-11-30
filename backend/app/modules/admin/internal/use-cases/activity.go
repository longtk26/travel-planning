package usecases

import (
	"context"

	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/dto"
)

// Activity is what travellers do: trips, generated plans, destinations, booking links.
func (uc *AdminUseCases) Activity(ctx context.Context, days int) (dto.ActivityDto, error) {
	from, today := uc.window(days)
	out := dto.ActivityDto{Generations: []entity.GenerationGroup{}, Destinations: []entity.DestinationRank{}, Clicks: []entity.NamedCount{}}
	err := firstErr(
		func() (err error) { out.Trips, err = uc.reports.TripStats(ctx, from); return },
		func() (err error) { out.TripsByDay, err = uc.reports.TripsByDay(ctx, from, today); return },
		func() error {
			rows, err := uc.reports.Generations(ctx, from)
			out.Generations = append(out.Generations, rows...)
			return err
		},
		func() error {
			rows, err := uc.reports.TopDestinations(ctx, from, topRows)
			out.Destinations = append(out.Destinations, rows...)
			return err
		},
		func() error {
			rows, err := uc.reports.BookingClicks(ctx, from)
			out.Clicks = append(out.Clicks, rows...)
			return err
		},
		func() (err error) { out.Queue, err = uc.queue(ctx); return },
	)
	if err != nil {
		return dto.ActivityDto{}, uc.fail(err)
	}
	return out, nil
}
