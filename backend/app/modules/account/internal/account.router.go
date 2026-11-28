package internal

import (
	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/app/middlewares"
	"github.com/longtk26/travel-planning/backend/app/modules/account/dto"
)

type AccountRouter struct {
	presenter *AccountPresenter
}

func RegisterRoutes(router *gin.Engine, r *AccountRouter) {
	r.Register(router)
}

func NewAccountRouter(presenter *AccountPresenter) *AccountRouter {
	return &AccountRouter{presenter: presenter}
}

// Register mounts Google sign-in (the only account type) and the session endpoints.
func (r *AccountRouter) Register(router *gin.Engine) {
	auth := router.Group("api/v1/auth")
	{
		// No per-route limiter: those are one shared bucket for everyone (burst 1), which would turn two people signing
		// in at the same moment into a 429. The engine's global limiter applies.
		auth.GET("/google", middlewares.ValidateQueryParams[dto.StartQueryDto](), r.presenter.StartGoogle)
		auth.GET("/google/callback", middlewares.ValidateQueryParams[dto.CallbackQueryDto](), r.presenter.GoogleCallback)
		auth.GET("/me", r.presenter.Me)
		auth.POST("/logout", r.presenter.Logout)
	}
}
