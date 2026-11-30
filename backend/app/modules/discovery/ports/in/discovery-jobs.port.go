package in

import (
	"context"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
)

// IDiscoveryJobs are the data-management operations the discovery module offers to the CLI
// (and later to the admin CMS in Epic 8). Implemented by DiscoveryUseCases.
type IDiscoveryJobs interface {
	SeedDestinations(ctx context.Context, seeds []dto.DestinationSeedDto) (dto.SeedResultDto, error)
	ImportPlaces(ctx context.Context, destinationSlug string, rows []dto.PlaceImportRowDto) (dto.ImportResultDto, error)
	SyncGoogleSnapshots(ctx context.Context) (dto.SyncResultDto, error)
	// DiscoverPlaces finds places on Google for one destination (or all when slug is empty).
	// Destinations discovered within the refresh window are skipped unless force is set.
	DiscoverPlaces(ctx context.Context, destinationSlug string, force bool) (dto.DiscoveryResultDto, error)
	// RecomputeScores recomputes one destination, or all destinations when slug is empty.
	RecomputeScores(ctx context.Context, destinationSlug string) error
	GoogleUsageReport(ctx context.Context) (dto.GoogleUsageReportDto, error)
	// GoogleActivity is the usage history over the last billing days, what the calls were for and what failed.
	GoogleActivity(ctx context.Context, days int) (dto.GoogleActivityDto, error)
	PurgeGoogleCalls(ctx context.Context) error
	// PrepareDestinations is one pass of the preparer for destinations requested by travellers: refreshes expiring
	// Google coordinates, then discovers places for at most one destination. Reports whether one was worked on.
	PrepareDestinations(ctx context.Context) (bool, error)
}
