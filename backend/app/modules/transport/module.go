package transport

import (
	"github.com/longtk26/travel-planning/backend/app/modules/transport/infrastructure/persistence"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/internal"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/internal/mapper"
	usecases "github.com/longtk26/travel-planning/backend/app/modules/transport/internal/use-cases"
	transportin "github.com/longtk26/travel-planning/backend/app/modules/transport/ports/in"
	"go.uber.org/fx"
)

// NewTransportModule wires Epic 3 (Transportation): curated routes, arrival transfers, local prices and the
// provider directory. It reads destinations and searches Google through the discovery module's ports, and
// offers ITransportCatalog to the itinerary module.
func NewTransportModule() fx.Option {
	return fx.Options(
		fx.Provide(
			internal.NewTransportRouter,
			internal.NewTransportPresenter,
			usecases.NewTransportUseCases,
			func(uc *usecases.TransportUseCases) usecases.ITransportUseCases { return uc },
			func(uc *usecases.TransportUseCases) transportin.ITransportCatalog { return uc },
			func(uc *usecases.TransportUseCases) transportin.ITransportJobs { return uc },
			persistence.NewCatalogRepository,
			persistence.NewProviderRepository,
			mapper.NewTransportMapper,
		),
		fx.Invoke(internal.RegisterRoutes),
	)
}
