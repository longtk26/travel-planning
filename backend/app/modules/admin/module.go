package admin

import (
	"context"
	"time"

	"github.com/longtk26/travel-planning/backend/app/middlewares"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/infrastructure/persistence"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/infrastructure/traffic"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/internal"
	usecases "github.com/longtk26/travel-planning/backend/app/modules/admin/internal/use-cases"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/rs/zerolog"
	"go.uber.org/fx"
)

const (
	flushEvery   = 15 * time.Second
	purgeEvery   = 24 * time.Hour
	statsKept    = 90 * 24 * time.Hour
	activityKept = 400 * 24 * time.Hour
)

// NewAdminModule wires the admin's read-only monitoring (E8-S9) and the request counters behind it.
func NewAdminModule() fx.Option {
	return fx.Options(
		fx.Provide(
			internal.NewAdminRouter,
			internal.NewAdminPresenter,
			usecases.NewAdminUseCases,
			func(uc *usecases.AdminUseCases) usecases.IAdminUseCases { return uc },
			persistence.NewReportRepository,
			persistence.NewRequestStatsRepository,
			traffic.NewRecorder,
			func(r *traffic.Recorder) middlewares.RequestRecorder { return r },
		),
		fx.Invoke(internal.RegisterRoutes),
	)
}

// StartRecorder saves the request counters every few seconds and deletes monitoring data past its retention, in the
// API process only.
func StartRecorder(lc fx.Lifecycle, recorder *traffic.Recorder, stats domain.IRequestStatsRepository, jobs discoveryin.IDiscoveryJobs, logger zerolog.Logger) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	flush := func(ctx context.Context) {
		if err := recorder.Flush(ctx); err != nil {
			logger.Warn().Err(err).Msg("Saving request counters failed; they are kept for the next try")
		}
	}
	purge := func() {
		now := time.Now()
		if err := stats.Purge(ctx, now.Add(-statsKept), now.Add(-activityKept)); err != nil && ctx.Err() == nil {
			logger.Warn().Err(err).Msg("Purging request counters failed")
		}
		if err := jobs.PurgeGoogleCalls(ctx); err != nil && ctx.Err() == nil {
			logger.Warn().Err(err).Msg("Purging Google call logs failed")
		}
	}
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				purge()
				flushes, purges := time.NewTicker(flushEvery), time.NewTicker(purgeEvery)
				defer flushes.Stop()
				defer purges.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-flushes.C:
						flush(ctx)
					case <-purges.C:
						purge()
					}
				}
			}()
			return nil
		},
		OnStop: func(stopCtx context.Context) error {
			cancel()
			select {
			case <-done:
			case <-stopCtx.Done():
			}
			flush(stopCtx)
			return nil
		},
	})
}
