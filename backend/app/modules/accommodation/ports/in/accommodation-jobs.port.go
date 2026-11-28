package in

import (
	"context"

	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/dto"
)

// IAccommodationJobs are the data jobs the CLI runs (later the admin CMS, Epic 8).
type IAccommodationJobs interface {
	SeedAreas(ctx context.Context, seed dto.AccommodationSeedDto) (dto.AreaSeedResultDto, error)
	// DiscoverStays finds places to stay on Google for one destination (all when slug is empty); destinations
	// discovered within the refresh window are skipped unless force is set.
	DiscoverStays(ctx context.Context, destinationSlug string, force bool) (dto.StayDiscoveryResultDto, error)
}
