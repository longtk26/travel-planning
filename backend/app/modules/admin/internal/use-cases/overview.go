package usecases

import (
	"context"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/dto"
	discoverydto "github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
)

// Overview is the admin's first page: what needs attention, and the headline numbers.
func (uc *AdminUseCases) Overview(ctx context.Context) (dto.OverviewDto, error) {
	now := uc.now()
	dayAgo := now.Add(-24 * time.Hour)
	out := dto.OverviewDto{CheckedAt: now}
	var activity discoverydto.GoogleActivityDto
	var data entity.DataHealth
	err := firstErr(
		func() (err error) { out.Users, err = uc.reports.UserStats(ctx, now); return },
		func() (err error) { out.Google, err = uc.discovery.GoogleUsageReport(ctx); return },
		func() (err error) { activity, err = uc.discovery.GoogleActivity(ctx, 1); return },
		func() error {
			trips, err := uc.reports.TripStats(ctx, now.Add(-7*24*time.Hour))
			out.Trips7d = trips.Created
			return err
		},
		func() (err error) {
			out.Requests24h, out.Errors24h, err = uc.reports.ServerErrorsSince(ctx, dayAgo)
			return
		},
		func() (err error) { out.Queue, err = uc.queue(ctx); return },
		func() (err error) { data, err = uc.reports.DataHealth(ctx, now); return },
	)
	if err != nil {
		return dto.OverviewDto{}, uc.fail(err)
	}

	in := rules.Input{
		Now: now, GoogleEnabled: out.Google.Enabled, DayResetsAt: out.Google.DayResetsAt, MonthResetsAt: out.Google.MonthResetsAt,
		Requests: out.Requests24h, ServerErrors: out.Errors24h, Queue: out.Queue, Data: data,
	}
	for _, s := range out.Google.SKUs {
		in.SKUs = append(in.SKUs, rules.GoogleSKU{SKU: s.SKU, Calls: s.MonthCalls, Cap: s.MonthlyCap, BlockedBy: s.BlockedBy, Refused: s.MonthRefused})
	}
	for _, b := range out.Google.DailyBudgets {
		in.Budgets = append(in.Budgets, rules.GoogleBudget{Family: b.Family, Calls: b.Calls, Budget: b.Budget})
	}
	for _, f := range activity.Failures {
		if f.LastAt.Before(dayAgo) {
			continue
		}
		in.GoogleFailures += f.Count
		if f.Outcome == "limited" {
			in.GoogleLimited += f.Count
		}
	}
	out.Alerts = rules.Alerts(in)
	return out, nil
}
