package app

import (
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation"
	"github.com/longtk26/travel-planning/backend/app/modules/auth"
	"github.com/longtk26/travel-planning/backend/app/modules/database"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary"
	"github.com/longtk26/travel-planning/backend/app/modules/transport"
	"github.com/longtk26/travel-planning/backend/app/modules/users"
	"github.com/longtk26/travel-planning/backend/configs"
	"go.uber.org/fx"
)

// coreOptions are shared by the HTTP server and the CLI.
func coreOptions() fx.Option {
	return fx.Options(
		fx.Provide(
			configs.LoadConfig,
			configs.InitLoggerConfig,
			NewGinEngine,
		),
		database.NewDatabaseModule(),
		auth.NewAuthModule(),
		users.NewUserModule(),
		discovery.NewDiscoveryModule(),
		transport.NewTransportModule(),
		accommodation.NewAccommodationModule(),
		itinerary.NewItineraryModule(),
		fx.NopLogger,
	)
}

func BuildContainer() *fx.App {
	return fx.New(
		coreOptions(),
		fx.Provide(NewHTTPServer),
		fx.Invoke(RunHTTPServer),
	)
}

// BuildCLIContainer builds the same dependency graph without starting the HTTP server.
// Pass fx.Populate(...) to pull out what a command needs.
func BuildCLIContainer(opts ...fx.Option) *fx.App {
	return fx.New(append([]fx.Option{coreOptions()}, opts...)...)
}
