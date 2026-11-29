package discovery

import (
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/infrastructure/google"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/infrastructure/persistence"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/internal"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/internal/mapper"
	usecases "github.com/longtk26/travel-planning/backend/app/modules/discovery/internal/use-cases"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"go.uber.org/fx"
)

// NewDiscoveryModule wires Epic 1 (Destination Discovery): destinations, places, Google Places sync and ranking.
func NewDiscoveryModule() fx.Option {
	return fx.Options(
		fx.Provide(
			internal.NewDiscoveryRouter,
			internal.NewDiscoveryPresenter,
			usecases.NewDiscoveryUseCases,
			func(uc *usecases.DiscoveryUseCases) usecases.IDiscoveryUseCases { return uc },
			func(uc *usecases.DiscoveryUseCases) discoveryin.IDiscoveryJobs { return uc },
			func(uc *usecases.DiscoveryUseCases) discoveryin.IPlaceCatalog { return uc },
			func(uc *usecases.DiscoveryUseCases) discoveryin.IBusinessSearch { return uc },
			persistence.NewDestinationRepository,
			persistence.NewPlaceRepository,
			persistence.NewGoogleUsageRepository,
			google.NewPlacesClient,
			google.NewGeocodingClient,
			mapper.NewDiscoveryMapper,
		),
		fx.Invoke(internal.RegisterRoutes),
	)
}
