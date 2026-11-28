package accommodation

import (
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/infrastructure/persistence"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/internal"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/internal/mapper"
	usecases "github.com/longtk26/travel-planning/backend/app/modules/accommodation/internal/use-cases"
	stayin "github.com/longtk26/travel-planning/backend/app/modules/accommodation/ports/in"
	"go.uber.org/fx"
)

// NewAccommodationModule wires Epic 4 (Accommodation): curated areas, places to stay found on Google, room splits,
// booking links. It reads destinations and searches Google through the discovery module's ports, and offers
// IStayCatalog to the itinerary module.
func NewAccommodationModule() fx.Option {
	return fx.Options(
		fx.Provide(
			internal.NewAccommodationRouter,
			internal.NewAccommodationPresenter,
			usecases.NewAccommodationUseCases,
			func(uc *usecases.AccommodationUseCases) usecases.IAccommodationUseCases { return uc },
			func(uc *usecases.AccommodationUseCases) stayin.IStayCatalog { return uc },
			func(uc *usecases.AccommodationUseCases) stayin.IAccommodationJobs { return uc },
			persistence.NewAreaRepository,
			persistence.NewStayRepository,
			mapper.NewAccommodationMapper,
		),
		fx.Invoke(internal.RegisterRoutes),
	)
}
