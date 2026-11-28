package internal

import (
	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/app/middlewares"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/dto"
)

type TransportRouter struct {
	presenter *TransportPresenter
}

func RegisterRoutes(router *gin.Engine, r *TransportRouter) {
	r.Register(router)
}

func NewTransportRouter(presenter *TransportPresenter) *TransportRouter {
	return &TransportRouter{presenter: presenter}
}

// Register mounts the public transport guide (Epic 3). Trip-specific transport lives under the trips API.
func (r *TransportRouter) Register(router *gin.Engine) {
	v1 := router.Group("api/v1")
	{
		v1.GET("/destinations/:slug/transport", middlewares.ValidateQueryParams[dto.GuideQueryDto](), r.presenter.GetGuide)
	}
}
