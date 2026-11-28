package internal

import (
	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/app/middlewares"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/dto"
)

type AccommodationRouter struct {
	presenter *AccommodationPresenter
}

func RegisterRoutes(router *gin.Engine, r *AccommodationRouter) {
	r.Register(router)
}

func NewAccommodationRouter(presenter *AccommodationPresenter) *AccommodationRouter {
	return &AccommodationRouter{presenter: presenter}
}

// Register mounts the public accommodation API (Epic 4). The trip's stay lives under the trips API.
func (r *AccommodationRouter) Register(router *gin.Engine) {
	v1 := router.Group("api/v1")
	{
		v1.GET("/destinations/:slug/stays", middlewares.ValidateQueryParams[dto.StayQueryDto](), r.presenter.GetDestinationStays)
		// Each click is a row: a tighter limiter keeps scripted clicks from inflating the counts.
		v1.GET("/stays/:id/book",
			middlewares.ShortTermRateLimitMiddleware(),
			middlewares.ValidateQueryParams[dto.BookQueryDto](),
			r.presenter.Book,
		)
	}
}
