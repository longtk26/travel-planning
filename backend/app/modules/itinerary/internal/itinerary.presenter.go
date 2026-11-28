package internal

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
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

func tripToken(c *gin.Context) string {
	token, _ := c.Cookie(tripCookiePrefix + c.Param("id"))
	return token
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
	data, token, err := p.uc.CreateTrip(c.Request.Context(), body)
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
	data, err := p.uc.ListMyTrips(c.Request.Context(), tokens, query.Lang)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) GetTrip(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.LangQueryDto](c)
	data, err := p.uc.GetTrip(c.Request.Context(), c.Param("id"), tripToken(c), query.Lang)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) UpdateTrip(c *gin.Context) {
	body := pkg.MustGetBody[dto.UpdateTripDto](c)
	data, err := p.uc.UpdateTrip(c.Request.Context(), c.Param("id"), tripToken(c), body)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) GenerateItinerary(c *gin.Context) {
	body := pkg.MustGetBody[dto.GenerateDto](c)
	data, err := p.uc.GenerateItinerary(c.Request.Context(), c.Param("id"), tripToken(c), body)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) SaveItinerary(c *gin.Context) {
	body := pkg.MustGetBody[dto.SaveItineraryDto](c)
	data, err := p.uc.SaveItinerary(c.Request.Context(), c.Param("id"), tripToken(c), body)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) ListVersions(c *gin.Context) {
	data, err := p.uc.ListVersions(c.Request.Context(), c.Param("id"), tripToken(c))
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) RestoreVersion(c *gin.Context) {
	version, err := strconv.Atoi(c.Param("version"))
	if err != nil || version < 1 {
		_ = c.Error(exceptions.ErrNotFound("Version not found", err))
		return
	}
	query, _ := pkg.GetQuery[dto.LangQueryDto](c)
	data, err := p.uc.RestoreVersion(c.Request.Context(), c.Param("id"), tripToken(c), version, query.Lang)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) SuggestAlternatives(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.LangQueryDto](c)
	data, err := p.uc.SuggestAlternatives(c.Request.Context(), c.Param("id"), tripToken(c), c.Param("itemId"), query.Lang)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) GetTripTransport(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.LangQueryDto](c)
	data, err := p.uc.GetTripTransport(c.Request.Context(), c.Param("id"), tripToken(c), query.Lang)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) SaveTripTransport(c *gin.Context) {
	body := pkg.MustGetBody[dto.SaveTransportDto](c)
	data, err := p.uc.SaveTripTransport(c.Request.Context(), c.Param("id"), tripToken(c), body)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) GetTripStay(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.StayFilterDto](c)
	data, err := p.uc.GetTripStay(c.Request.Context(), c.Param("id"), tripToken(c), query)
	respond(c, http.StatusOK, data, err)
}

func (p *ItineraryPresenter) SaveTripStay(c *gin.Context) {
	body := pkg.MustGetBody[dto.SaveStayDto](c)
	data, err := p.uc.SaveTripStay(c.Request.Context(), c.Param("id"), tripToken(c), body)
	respond(c, http.StatusOK, data, err)
}
