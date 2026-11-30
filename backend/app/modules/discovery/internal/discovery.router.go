package internal

import (
	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/app/middlewares"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
)

type DiscoveryRouter struct {
	presenter *DiscoveryPresenter
}

func RegisterRoutes(router *gin.Engine, dr *DiscoveryRouter) {
	dr.Register(router)
}

func NewDiscoveryRouter(presenter *DiscoveryPresenter) *DiscoveryRouter {
	return &DiscoveryRouter{presenter: presenter}
}

// Register mounts the public, traveller-facing discovery API (Epic 1). Admin routes come with Epic 8.
func (dr *DiscoveryRouter) Register(router *gin.Engine) {
	v1 := router.Group("api/v1")
	{
		v1.GET("/destinations",
			middlewares.ValidateQueryParams[dto.ListDestinationsQueryDto](),
			dr.presenter.ListDestinations,
		)
		v1.GET("/destinations/:slug",
			middlewares.ValidateQueryParams[dto.LangQueryDto](),
			dr.presenter.GetDestination,
		)
		v1.GET("/destinations/:slug/places",
			middlewares.ValidateQueryParams[dto.ListPlacesQueryDto](),
			dr.presenter.ListPlaces,
		)
		// Destinations on request: the homepage search, and asking for a place that is not in the notebook yet.
		v1.GET("/destination-lookup",
			middlewares.ValidateQueryParams[dto.DestinationLookupQueryDto](),
			dr.presenter.LookupDestination,
		)
		v1.POST("/destination-requests",
			middlewares.RequireUser(),
			middlewares.ValidateRequestBody[dto.RequestDestinationDto](),
			dr.presenter.RequestDestination,
		)
		// "Điểm đến của bạn": the requested destinations this traveller asked for or opened.
		v1.GET("/my-destinations",
			middlewares.RequireUser(),
			middlewares.ValidateQueryParams[dto.LangQueryDto](),
			dr.presenter.ListMyDestinations,
		)
		v1.PUT("/my-destinations/:slug", middlewares.RequireUser(), dr.presenter.OpenMyDestination)
		v1.DELETE("/my-destinations/:slug", middlewares.RequireUser(), dr.presenter.ForgetMyDestination)
		v1.GET("/places/:id",
			middlewares.ValidateQueryParams[dto.LangQueryDto](),
			dr.presenter.GetPlace,
		)
		v1.GET("/places/:id/photos/:index",
			middlewares.ValidateQueryParams[dto.PhotoQueryDto](),
			dr.presenter.GetPlacePhoto,
		)
	}
}
