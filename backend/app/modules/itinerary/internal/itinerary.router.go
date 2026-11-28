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

// Register mounts the trips API (Epic 2) and group trips (Epic 5). Routes under /:id need the trip's edit-token
// cookie (anonymous trips) or a signed-in owner or member.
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

		// Epic 5: group trips (Google account required to create or join; members see and note costs).
		lang := middlewares.ValidateQueryParams[dto.LangQueryDto]()
		trips.POST("/:id/group", middlewares.RequireUser(), middlewares.ValidateRequestBody[dto.CreateGroupDto](), p.CreateGroup)
		trips.GET("/:id/group", lang, p.GetGroup)
		trips.PATCH("/:id/group", middlewares.ValidateRequestBody[dto.UpdateGroupDto](), p.UpdateGroup)
		trips.POST("/:id/group/invite", middlewares.ValidateRequestBody[dto.InviteActionDto](), p.InviteAction)
		trips.POST("/:id/group/members", middlewares.ValidateRequestBody[dto.AddMemberDto](), p.AddMember)
		trips.PATCH("/:id/group/members/:memberId", middlewares.ValidateRequestBody[dto.ChangeRoleDto](), p.ChangeRole)
		trips.POST("/:id/group/members/:memberId/owner", lang, p.TransferOwnership)
		trips.DELETE("/:id/group/members/:memberId", middlewares.ValidateQueryParams[dto.RemoveMemberQueryDto](), p.RemoveMember)
		trips.POST("/:id/group/members/:memberId/claim", lang, p.ApproveClaim)
		trips.DELETE("/:id/group/members/:memberId/claim", lang, p.RejectClaim)
		trips.GET("/:id/costs", lang, p.ListCosts)
		trips.POST("/:id/costs", middlewares.ValidateRequestBody[dto.CostNoteDto](), p.CreateCost)
		trips.PUT("/:id/costs/:noteId", middlewares.ValidateRequestBody[dto.CostNoteDto](), p.UpdateCost)
		trips.DELETE("/:id/costs/:noteId", lang, p.DeleteCost)

		// Epic 7: settle up. Bank details are for this trip only; payments are recorded, never made, by the app.
		trips.PUT("/:id/payouts/:memberId", middlewares.ValidateRequestBody[dto.PayoutDto](), p.SetPayout)
		trips.PUT("/:id/payouts/:memberId/image", lang, p.SetPayoutImage)
		trips.DELETE("/:id/payouts/:memberId", lang, p.DeletePayout)
		trips.GET("/:id/payouts/:memberId/image", p.PayoutImage)
		trips.POST("/:id/payments", middlewares.ValidateRequestBody[dto.PaymentDto](), p.RecordPayment)
		trips.POST("/:id/payments/:paymentId/confirm", lang, p.ConfirmPayment)
		trips.DELETE("/:id/payments/:paymentId", lang, p.DeletePayment)
	}

	// Banks a member can pick when typing an account by hand.
	router.GET("api/v1/banks", r.presenter.ListBanks)

	invites := router.Group("api/v1/invites")
	{
		invites.GET("/:code", middlewares.ValidateQueryParams[dto.LangQueryDto](), r.presenter.GetInvite)
		invites.POST("/:code/join", middlewares.RequireUser(),
			middlewares.ValidateRequestBody[dto.JoinDto](), r.presenter.JoinInvite)
	}
}
