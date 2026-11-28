package in

import (
	"context"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
)

// IItineraryJobs are data-management operations for the CLI (and the admin CMS in Epic 8).
type IItineraryJobs interface {
	// SeedTemplates upserts curated templates, resolving places by name and validating each one (E2-S2).
	SeedTemplates(ctx context.Context, seeds []dto.TemplateSeedDto) ([]dto.TemplateSeedResultDto, error)
	// PurgePayouts deletes members' bank details past their expiry (Epic 7); returns how many.
	PurgePayouts(ctx context.Context) (int64, error)
}
