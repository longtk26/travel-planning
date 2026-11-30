package usecases

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/dto"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/configs"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
	"github.com/longtk26/travel-planning/backend/pkg/vntime"
	"github.com/rs/zerolog"
)

const (
	defaultDays     = 30
	defaultPageSize = 20
	topRows         = 10
	routeRows       = 25
)

// IAdminUseCases are the admin's read-only reports (E8-S9). The router lets admins in only.
type IAdminUseCases interface {
	Overview(ctx context.Context) (dto.OverviewDto, error)
	Google(ctx context.Context, days int) (dto.GoogleDto, error)
	Users(ctx context.Context, q dto.UsersQueryDto) (dto.UsersDto, error)
	Activity(ctx context.Context, days int) (dto.ActivityDto, error)
	System(ctx context.Context, days int) (dto.SystemDto, error)
}

var _ IAdminUseCases = (*AdminUseCases)(nil)

type AdminUseCases struct {
	reports     domain.IReportRepository
	discovery   discoveryin.IDiscoveryJobs
	adminEmails []string
	requestCap  int
	startedAt   time.Time
	logger      zerolog.Logger
	now         func() time.Time
}

func NewAdminUseCases(reports domain.IReportRepository, discovery discoveryin.IDiscoveryJobs, cfg *configs.Config, logger zerolog.Logger) *AdminUseCases {
	return &AdminUseCases{
		reports: reports, discovery: discovery, adminEmails: cfg.Auth.AdminEmails, requestCap: cfg.Discovery.MonthlyRequestCap,
		startedAt: time.Now(), logger: logger, now: time.Now,
	}
}

func (uc *AdminUseCases) isAdmin(email string) bool {
	return slices.Contains(uc.adminEmails, strings.ToLower(email))
}

// window is the last days days up to today, in Vietnam time.
func (uc *AdminUseCases) window(days int) (from, today time.Time) {
	if days <= 0 {
		days = defaultDays
	}
	today = vntime.Today(uc.now())
	return today.AddDate(0, 0, 1-days), today
}

func (uc *AdminUseCases) queue(ctx context.Context) (entity.RequestQueue, error) {
	now := uc.now()
	q, err := uc.reports.RequestQueue(ctx, time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()))
	q.MonthlyCap = uc.requestCap
	return q, err
}

func (uc *AdminUseCases) fail(err error) error {
	return exceptions.ErrInternalServerError("Failed to build the report", err)
}

// firstErr runs the parts of a report in order and stops at the first failure.
func firstErr(parts ...func() error) error {
	for _, part := range parts {
		if err := part(); err != nil {
			return err
		}
	}
	return nil
}
