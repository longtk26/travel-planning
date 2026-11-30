package usecases

import (
	"context"
	"strings"

	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/dto"
)

// Users lists the accounts with how much they use the app, searchable by name or email.
func (uc *AdminUseCases) Users(ctx context.Context, q dto.UsersQueryDto) (dto.UsersDto, error) {
	now := uc.now()
	from, today := uc.window(q.Days)
	out := dto.UsersDto{Page: max(q.Page, 1), PageSize: q.PageSize, Items: []entity.UserRow{}}
	if out.PageSize <= 0 {
		out.PageSize = defaultPageSize
	}
	err := firstErr(
		func() (err error) { out.Stats, err = uc.reports.UserStats(ctx, now); return },
		func() (err error) { out.NewByDay, err = uc.reports.NewUsersByDay(ctx, from, today); return },
		func() (err error) { out.ActiveByDay, err = uc.reports.ActiveUsersByDay(ctx, from, today); return },
		func() error {
			report, err := uc.discovery.GoogleUsageReport(ctx)
			if err != nil {
				return err
			}
			rows, total, err := uc.reports.Users(ctx, entity.UserQuery{
				Q: strings.TrimSpace(q.Q), Sort: q.Sort, Limit: out.PageSize, Offset: (out.Page - 1) * out.PageSize,
				CallsSince: billingMonthStart(report),
			}, now)
			out.Items, out.Total = append(out.Items, rows...), total
			return err
		},
	)
	if err != nil {
		return dto.UsersDto{}, uc.fail(err)
	}
	for i := range out.Items {
		out.Items[i].IsAdmin = uc.isAdmin(out.Items[i].Email)
	}
	return out, nil
}
