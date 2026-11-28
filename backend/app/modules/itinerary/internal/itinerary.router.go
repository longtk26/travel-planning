package internal

import (
	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/app/middlewares"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
)

type ItineraryRouter struct {
	presenter *ItineraryPresenter
}

func RegisterRoutes(router *gin.Engine, r *ItineraryRouter) {
	r.Register(router)
}

func NewItineraryRouter(presenter *ItineraryPresenter) *ItineraryRouter {
	return &ItineraryRouter{presenter: presenter}
}

// Register mounts the trips API (Epic 2). Every route under /:id needs the trip's edit-token cookie.
func (r *ItineraryRouter) Register(router *gin.Engine) {
	p := r.presenter
	trips := router.Group("api/v1/trips")
	{
		trips.POST("", middlewares.ValidateRequestBody[dto.CreateTripDto](), p.CreateTrip)
		trips.GET("/mine", middlewares.ValidateQueryParams[dto.LangQueryDto](), p.ListMyTrips)
		trips.GET("/:id", middlewares.ValidateQueryParams[dto.LangQueryDto](), p.GetTrip)
		trips.PATCH("/:id", middlewares.ValidateRequestBody[dto.UpdateTripDto](), p.UpdateTrip)
		// Generation may call the LLM: a tighter limiter caps token spend.
		trips.POST("/:id/generate",
			middlewares.MediumTermRateLimitMiddleware(),
			middlewares.ValidateRequestBody[dto.GenerateDto](),
			p.GenerateItinerary,
		)
		trips.PUT("/:id/itinerary", middlewares.ValidateRequestBody[dto.SaveItineraryDto](), p.SaveItinerary)
		trips.GET("/:id/versions", p.ListVersions)
		trips.POST("/:id/versions/:version/restore", middlewares.ValidateQueryParams[dto.LangQueryDto](), p.RestoreVersion)
		trips.GET("/:id/items/:itemId/alternatives", middlewares.ValidateQueryParams[dto.LangQueryDto](), p.SuggestAlternatives)
		// Epic 3: the trip's transport page and choice.
		trips.GET("/:id/transport", middlewares.ValidateQueryParams[dto.LangQueryDto](), p.GetTripTransport)
		trips.PUT("/:id/transport", middlewares.ValidateRequestBody[dto.SaveTransportDto](), p.SaveTripTransport)
		// Epic 4: the trip's place to stay.
		trips.GET("/:id/stay", middlewares.ValidateQueryParams[dto.StayFilterDto](), p.GetTripStay)
		trips.PUT("/:id/stay", middlewares.ValidateRequestBody[dto.SaveStayDto](), p.SaveTripStay)
	}
}
