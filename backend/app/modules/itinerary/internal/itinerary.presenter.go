package internal

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/app/middlewares"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	usecases "github.com/longtk26/travel-planning/backend/app/modules/itinerary/internal/use-cases"
	"github.com/longtk26/travel-planning/backend/configs"
	"github.com/longtk26/travel-planning/backend/pkg"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// Anonymous trips are owned by whoever holds the edit token. It lives in an httpOnly cookie per trip, scoped to the
// trips API, so page scripts never see it (CLAUDE.md: tokens in cookies, never localStorage). The browser reaches the
// API same-origin through the Next.js rewrite, so the cookie belongs to the site's domain.
const (
	tripCookiePrefix = "tp_trip_"
	tripCookiePath   = "/api/v1/trips"
)

type ItineraryPresenter struct {
	uc  usecases.IItineraryUseCases
	cfg *configs.Config
}

func NewItineraryPresenter(uc usecases.IItineraryUseCases, cfg *configs.Config) *ItineraryPresenter {
	return &ItineraryPresenter{uc: uc, cfg: cfg}
}

// caller is who makes the request: the trip's edit-token cookie and the signed-in Google account (Epic 5).
func caller(c *gin.Context) usecases.Caller {
	token, _ := c.Cookie(tripCookiePrefix + c.Param("id"))
	out := usecases.Caller{Token: token}
	if p, ok := middlewares.CurrentUser(c); ok {
		out.UserID, out.Email, out.Name, out.AvatarURL = p.UserID, p.Email, p.Name, p.AvatarURL
	}
	return out
}

func (p *ItineraryPresenter) setTripCookie(c *gin.Context, tripID, token string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(tripCookiePrefix+tripID, token, int(p.cfg.Itinerary.EditCookieMaxAge.Seconds()), tripCookiePath, "",
		p.cfg.Itinerary.CookieSecure, true)
}

func respond[T any](c *gin.Context, status int, data T, err error) {
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(status, data)
}

func (p *ItineraryPresenter) CreateTrip(c *gin.Context) {
	body := pkg.MustGetBody[dto.CreateTripDto](c)
	data, token, err := p.uc.CreateTrip(c.Request.Context(), caller(c), body)
	if err == nil {
		p.setTripCookie(c, data.Trip.ID, token)
	}
	respond(c, http.StatusCreated, data, err)
}

func (p *ItineraryPresenter) ListMyTrips(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.LangQueryDto](c)
	tokens := map[string]string{}
	for _, ck := range c.Request.Cookies() {
		if id, ok := strings.CutPrefix(ck.Name, tripCookiePrefix); ok {
			tokens[id] = ck.Value
		}
	}
	data, err := p.uc.ListMyTrips(c.Request.Context(), tokens, caller(c), query.Lang)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) GetTrip(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.LangQueryDto](c)
	data, err := p.uc.GetTrip(c.Request.Context(), c.Param("id"), caller(c), query.Lang)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) UpdateTrip(c *gin.Context) {
	body := pkg.MustGetBody[dto.UpdateTripDto](c)
	data, err := p.uc.UpdateTrip(c.Request.Context(), c.Param("id"), caller(c), body)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) GenerateItinerary(c *gin.Context) {
	body := pkg.MustGetBody[dto.GenerateDto](c)
	data, err := p.uc.GenerateItinerary(c.Request.Context(), c.Param("id"), caller(c), body)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) SaveItinerary(c *gin.Context) {
	body := pkg.MustGetBody[dto.SaveItineraryDto](c)
	data, err := p.uc.SaveItinerary(c.Request.Context(), c.Param("id"), caller(c), body)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) ListVersions(c *gin.Context) {
	data, err := p.uc.ListVersions(c.Request.Context(), c.Param("id"), caller(c))
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) RestoreVersion(c *gin.Context) {
	version, err := strconv.Atoi(c.Param("version"))
	if err != nil || version < 1 {
		_ = c.Error(exceptions.ErrNotFound("Version not found", err))
		return
	}
	query, _ := pkg.GetQuery[dto.LangQueryDto](c)
	data, err := p.uc.RestoreVersion(c.Request.Context(), c.Param("id"), caller(c), version, query.Lang)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) SuggestAlternatives(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.LangQueryDto](c)
	data, err := p.uc.SuggestAlternatives(c.Request.Context(), c.Param("id"), caller(c), c.Param("itemId"), query.Lang)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) GetTripTransport(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.LangQueryDto](c)
	data, err := p.uc.GetTripTransport(c.Request.Context(), c.Param("id"), caller(c), query.Lang)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) SaveTripTransport(c *gin.Context) {
	body := pkg.MustGetBody[dto.SaveTransportDto](c)
	data, err := p.uc.SaveTripTransport(c.Request.Context(), c.Param("id"), caller(c), body)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) GetTripStay(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.StayFilterDto](c)
	data, err := p.uc.GetTripStay(c.Request.Context(), c.Param("id"), caller(c), query)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) SaveTripStay(c *gin.Context) {
	body := pkg.MustGetBody[dto.SaveStayDto](c)
	data, err := p.uc.SaveTripStay(c.Request.Context(), c.Param("id"), caller(c), body)
	respond(c, http.StatusOK, data, err)
}

// ---------- Epic 5: group trips ----------

func lang(c *gin.Context) string {
	q, _ := pkg.GetQuery[dto.LangQueryDto](c)
	return q.Lang
}

func (p *ItineraryPresenter) CreateGroup(c *gin.Context) {
	body := pkg.MustGetBody[dto.CreateGroupDto](c)
	data, err := p.uc.CreateGroup(c.Request.Context(), c.Param("id"), caller(c), body)
	respond(c, http.StatusCreated, data, err)
}

func (p *ItineraryPresenter) GetGroup(c *gin.Context) {
	data, err := p.uc.GetGroup(c.Request.Context(), c.Param("id"), caller(c), lang(c))
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) UpdateGroup(c *gin.Context) {
	body := pkg.MustGetBody[dto.UpdateGroupDto](c)
	data, err := p.uc.UpdateGroup(c.Request.Context(), c.Param("id"), caller(c), body)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) InviteAction(c *gin.Context) {
	body := pkg.MustGetBody[dto.InviteActionDto](c)
	data, err := p.uc.InviteAction(c.Request.Context(), c.Param("id"), caller(c), body)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) AddMember(c *gin.Context) {
	body := pkg.MustGetBody[dto.AddMemberDto](c)
	data, err := p.uc.AddMember(c.Request.Context(), c.Param("id"), caller(c), body)
	respond(c, http.StatusCreated, data, err)
}

func (p *ItineraryPresenter) ChangeRole(c *gin.Context) {
	body := pkg.MustGetBody[dto.ChangeRoleDto](c)
	data, err := p.uc.ChangeRole(c.Request.Context(), c.Param("id"), c.Param("memberId"), caller(c), body)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) TransferOwnership(c *gin.Context) {
	data, err := p.uc.TransferOwnership(c.Request.Context(), c.Param("id"), c.Param("memberId"), caller(c), lang(c))
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) RemoveMember(c *gin.Context) {
	q, _ := pkg.GetQuery[dto.RemoveMemberQueryDto](c)
	data, err := p.uc.RemoveMember(c.Request.Context(), c.Param("id"), c.Param("memberId"), caller(c), q)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) ApproveClaim(c *gin.Context) {
	data, err := p.uc.ResolveClaim(c.Request.Context(), c.Param("id"), c.Param("memberId"), caller(c), true, lang(c))
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) RejectClaim(c *gin.Context) {
	data, err := p.uc.ResolveClaim(c.Request.Context(), c.Param("id"), c.Param("memberId"), caller(c), false, lang(c))
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) GetInvite(c *gin.Context) {
	data, err := p.uc.GetInvite(c.Request.Context(), c.Param("code"), caller(c), lang(c))
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) JoinInvite(c *gin.Context) {
	body := pkg.MustGetBody[dto.JoinDto](c)
	data, err := p.uc.JoinInvite(c.Request.Context(), c.Param("code"), caller(c), body)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) ListCosts(c *gin.Context) {
	data, err := p.uc.ListCosts(c.Request.Context(), c.Param("id"), caller(c), lang(c))
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) CreateCost(c *gin.Context) {
	body := pkg.MustGetBody[dto.CostNoteDto](c)
	data, err := p.uc.CreateCost(c.Request.Context(), c.Param("id"), caller(c), body)
	respond(c, http.StatusCreated, data, err)
}

func (p *ItineraryPresenter) UpdateCost(c *gin.Context) {
	body := pkg.MustGetBody[dto.CostNoteDto](c)
	data, err := p.uc.UpdateCost(c.Request.Context(), c.Param("id"), c.Param("noteId"), caller(c), body)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) DeleteCost(c *gin.Context) {
	data, err := p.uc.DeleteCost(c.Request.Context(), c.Param("id"), c.Param("noteId"), caller(c), lang(c))
	respond(c, http.StatusOK, data, err)
}

// Epic 7: settle up.

func (p *ItineraryPresenter) SetPayout(c *gin.Context) {
	body := pkg.MustGetBody[dto.PayoutDto](c)
	data, err := p.uc.SetPayout(c.Request.Context(), c.Param("id"), c.Param("memberId"), caller(c), body)
	respond(c, http.StatusOK, data, err)
}

// SetPayoutImage takes the image itself as the request body (the browser downsizes it first).
func (p *ItineraryPresenter) SetPayoutImage(c *gin.Context) {
	image, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, usecases.MaxPayoutImageLen+1))
	if err != nil {
		_ = c.Error(exceptions.ErrBadRequest("the image must be at most 1 MB", err))
		return
	}
	data, err := p.uc.SetPayoutImage(c.Request.Context(), c.Param("id"), c.Param("memberId"), caller(c), image, lang(c))
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) DeletePayout(c *gin.Context) {
	data, err := p.uc.DeletePayout(c.Request.Context(), c.Param("id"), c.Param("memberId"), caller(c), lang(c))
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) PayoutImage(c *gin.Context) {
	image, kind, err := p.uc.PayoutImage(c.Request.Context(), c.Param("id"), c.Param("memberId"), caller(c))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Header("Cache-Control", "private, no-store") // personal data: never kept by caches
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, kind, image)
}

func (p *ItineraryPresenter) RecordPayment(c *gin.Context) {
	body := pkg.MustGetBody[dto.PaymentDto](c)
	data, err := p.uc.RecordPayment(c.Request.Context(), c.Param("id"), caller(c), body)
	respond(c, http.StatusCreated, data, err)
}

func (p *ItineraryPresenter) ConfirmPayment(c *gin.Context) {
	data, err := p.uc.ConfirmPayment(c.Request.Context(), c.Param("id"), c.Param("paymentId"), caller(c), lang(c))
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) DeletePayment(c *gin.Context) {
	data, err := p.uc.DeletePayment(c.Request.Context(), c.Param("id"), c.Param("paymentId"), caller(c), lang(c))
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) ListBanks(c *gin.Context) {
	c.Header("Cache-Control", "public, max-age=86400")
	c.JSON(http.StatusOK, gin.H{"items": rules.Banks})
}
