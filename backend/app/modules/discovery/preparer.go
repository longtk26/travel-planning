package discovery

import (
	"context"
	"time"

	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/configs"
	"github.com/rs/zerolog"
	"go.uber.org/fx"
)

const preparerIdle = 15 * time.Second

// StartPreparer runs the preparer of requested destinations in the API process (invoked by the HTTP container only,
// never by the CLI). It works outside any request: travellers see "preparing" and poll the destination. With several
// API processes each one claims work with SKIP LOCKED. Disable with DESTINATION_REQUESTS_PREPARE=false.
func StartPreparer(lc fx.Lifecycle, jobs discoveryin.IDiscoveryJobs, cfg *configs.Config, logger zerolog.Logger) {
	if !cfg.Discovery.PrepareRequests {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				for {
					worked, err := jobs.PrepareDestinations(ctx)
					if err != nil && ctx.Err() == nil {
						logger.Error().Err(err).Msg("Preparing a requested destination failed")
					}
					wait := preparerIdle
					if worked && err == nil {
						wait = time.Second // more may be queued
					}
					select {
					case <-ctx.Done():
						return
					case <-time.After(wait):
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
			return nil
		},
	})
}
