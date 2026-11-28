package auth

import (
	authInternal "github.com/longtk26/travel-planning/backend/app/modules/auth/internal"
	"go.uber.org/fx"
)

func NewAuthModule() fx.Option {
	return fx.Options(
		fx.Provide(
			authInternal.NewAuthRouter,
			authInternal.NewAuthPresenter,
			authInternal.NewAuthUseCase,
			authInternal.NewAuthMapper,
		),
		fx.Invoke(
			authInternal.RegisterRoutes,
		),
	)
}
