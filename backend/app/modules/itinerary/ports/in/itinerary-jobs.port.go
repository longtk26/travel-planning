package in

import (
	"context"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
)

// IItineraryJobs are data-management operations for the CLI (and the admin CMS in Epic 8).
type IItineraryJobs interface {
	// SeedTemplates upserts curated templates, resolving places by name and validating each one (E2-S2).
	SeedTemplates(ctx context.Context, seeds []dto.TemplateSeedDto) ([]dto.TemplateSeedResultDto, error)
}
