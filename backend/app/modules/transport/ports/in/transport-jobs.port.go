package in

import (
	"context"

	"github.com/longtk26/travel-planning/backend/app/modules/transport/dto"
)

// ITransportJobs are the data jobs the CLI runs (later the admin CMS, Epic 8). Implemented by TransportUseCases.
type ITransportJobs interface {
	// SeedTransport upserts curated providers and every destination's routes, arrival points and local prices.
	SeedTransport(ctx context.Context, seed dto.TransportSeedDto) (dto.TransportSeedResultDto, error)
	// DiscoverProviders finds rental providers on Google for one destination (all when slug is empty).
	// Destinations discovered within the refresh window are skipped unless force is set.
	DiscoverProviders(ctx context.Context, destinationSlug string, force bool) (dto.ProviderDiscoveryResultDto, error)
}
