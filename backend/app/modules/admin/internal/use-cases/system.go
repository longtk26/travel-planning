package usecases

import (
	"context"

	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/dto"
)

// System is the API's traffic and errors, and whether the data is kept fresh.
func (uc *AdminUseCases) System(ctx context.Context, days int) (dto.SystemDto, error) {
	from, today := uc.window(days)
	out := dto.SystemDto{Routes: []entity.RouteStats{}, StartedAt: uc.startedAt}
	err := firstErr(
		func() (err error) { out.Traffic, err = uc.reports.TrafficByDay(ctx, from, today); return },
		func() error {
			rows, err := uc.reports.Routes(ctx, from, routeRows)
			out.Routes = append(out.Routes, rows...)
			return err
		},
		func() (err error) { out.Data, err = uc.reports.DataHealth(ctx, uc.now()); return },
		func() (err error) { out.Queue, err = uc.queue(ctx); return },
	)
	if err != nil {
		return dto.SystemDto{}, uc.fail(err)
	}
	return out, nil
}
