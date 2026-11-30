package usecases

import (
	"context"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/dto"
	discoverydto "github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
)

// Google is the API usage against its limits, with its history and what the calls were for.
func (uc *AdminUseCases) Google(ctx context.Context, days int) (dto.GoogleDto, error) {
	if days <= 0 {
		days = defaultDays
	}
	out := dto.GoogleDto{Users: []entity.GoogleUser{}}
	err := firstErr(
		func() (err error) { out.Report, err = uc.discovery.GoogleUsageReport(ctx); return },
		func() (err error) { out.GoogleActivityDto, err = uc.discovery.GoogleActivity(ctx, days); return },
		func() error {
			users, err := uc.reports.GoogleUsers(ctx, billingMonthStart(out.Report), topRows)
			out.Users = append(out.Users, users...)
			return err
		},
	)
	if err != nil {
		return dto.GoogleDto{}, uc.fail(err)
	}
	return out, nil
}

// billingMonthStart is the first moment of the report's month in Google's billing timezone.
func billingMonthStart(r discoverydto.GoogleUsageReportDto) time.Time {
	d := r.MonthResetsAt
	return time.Date(d.Year(), d.Month()-1, 1, 0, 0, 0, 0, d.Location())
}
