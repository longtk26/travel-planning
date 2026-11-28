package account

import (
	"github.com/longtk26/travel-planning/backend/app/middlewares"
	"github.com/longtk26/travel-planning/backend/app/modules/account/infrastructure/google"
	"github.com/longtk26/travel-planning/backend/app/modules/account/infrastructure/persistence"
	"github.com/longtk26/travel-planning/backend/app/modules/account/internal"
	usecases "github.com/longtk26/travel-planning/backend/app/modules/account/internal/use-cases"
	accountin "github.com/longtk26/travel-planning/backend/app/modules/account/ports/in"
	"go.uber.org/fx"
)

// NewAccountModule wires accounts (Epic 5 / E8-S1): Google sign-in only, httpOnly session cookies with rotation. It
// provides the SessionResolver the Gin engine uses to put the signed-in user on every request.
func NewAccountModule() fx.Option {
	return fx.Options(
		fx.Provide(
			internal.NewAccountRouter,
			internal.NewAccountPresenter,
			usecases.NewAccountUseCases,
			func(uc *usecases.AccountUseCases) usecases.IAccountUseCases { return uc },
			func(uc *usecases.AccountUseCases) middlewares.SessionResolver { return uc },
			func(uc *usecases.AccountUseCases) accountin.IUserDirectory { return uc },
			persistence.NewUserRepository,
			persistence.NewSessionRepository,
			google.NewOAuthClient,
		),
		fx.Invoke(internal.RegisterRoutes),
	)
}
