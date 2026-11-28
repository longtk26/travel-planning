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
	// RecomputeScores recomputes one destination, or all destinations when slug is empty.
	RecomputeScores(ctx context.Context, destinationSlug string) error
	GoogleUsageReport(ctx context.Context) (dto.GoogleUsageReportDto, error)
}
