package itinerary

import (
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/infrastructure/llm"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/infrastructure/persistence"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/internal"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/internal/mapper"
	usecases "github.com/longtk26/travel-planning/backend/app/modules/itinerary/internal/use-cases"
	itineraryin "github.com/longtk26/travel-planning/backend/app/modules/itinerary/ports/in"
	"go.uber.org/fx"
)

// NewItineraryModule wires Epic 2 (Itinerary Planning): trips, generation, editing, versions and templates.
// It reads places through the discovery module's IPlaceCatalog port and transport through the transport module's
// ITransportCatalog port (Epic 3) and stays through the accommodation module's IStayCatalog port (Epic 4).
func NewItineraryModule() fx.Option {
	return fx.Options(
		fx.Provide(
			internal.NewItineraryRouter,
			internal.NewItineraryPresenter,
			usecases.NewItineraryUseCases,
			func(uc *usecases.ItineraryUseCases) usecases.IItineraryUseCases { return uc },
			func(uc *usecases.ItineraryUseCases) itineraryin.IItineraryJobs { return uc },
			persistence.NewTripRepository,
			persistence.NewGroupRepository,
			persistence.NewTemplateRepository,
			persistence.NewGenerationLogRepository,
			llm.NewClaudeProposer,
			mapper.NewItineraryMapper,
		),
		fx.Invoke(internal.RegisterRoutes),
	)
}
