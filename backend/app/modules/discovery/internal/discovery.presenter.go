package internal

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/app/middlewares"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	usecases "github.com/longtk26/travel-planning/backend/app/modules/discovery/internal/use-cases"
	"github.com/longtk26/travel-planning/backend/pkg"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

type DiscoveryPresenter struct {
	uc usecases.IDiscoveryUseCases
}

func NewDiscoveryPresenter(uc usecases.IDiscoveryUseCases) *DiscoveryPresenter {
	return &DiscoveryPresenter{uc: uc}
}

func (p *DiscoveryPresenter) ListDestinations(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.ListDestinationsQueryDto](c)
	data, err := p.uc.ListDestinations(c.Request.Context(), query)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, data)
}

func (p *DiscoveryPresenter) GetDestination(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.LangQueryDto](c)
	data, err := p.uc.GetDestinationOverview(c.Request.Context(), c.Param("slug"), query.Lang)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, data)
}

func (p *DiscoveryPresenter) ListPlaces(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.ListPlacesQueryDto](c)
	data, err := p.uc.ListPlaces(c.Request.Context(), c.Param("slug"), query)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, data)
}

func (p *DiscoveryPresenter) GetPlace(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.LangQueryDto](c)
	data, err := p.uc.GetPlaceDetail(c.Request.Context(), c.Param("id"), query.Lang)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, data)
}

// GetPlacePhoto redirects to a short-lived Google photo URL.
func (p *DiscoveryPresenter) GetPlacePhoto(c *gin.Context) {
	index, err := strconv.Atoi(c.Param("index"))
	if err != nil {
		_ = c.Error(exceptions.ErrNotFound("Photo not found", err))
		return
	}
	query, _ := pkg.GetQuery[dto.PhotoQueryDto](c)
	uri, err := p.uc.GetPlacePhotoURL(c.Request.Context(), c.Param("id"), index, query.MaxWidth)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Header("Cache-Control", "public, max-age=3600")
	c.Redirect(http.StatusFound, uri)
}

func (p *DiscoveryPresenter) LookupDestination(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.DestinationLookupQueryDto](c)
	data, err := p.uc.LookupDestination(c.Request.Context(), query.Q, query.Lang)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, data)
}

func (p *DiscoveryPresenter) RequestDestination(c *gin.Context) {
	body := pkg.MustGetBody[dto.RequestDestinationDto](c)
	user, _ := middlewares.CurrentUser(c) // RequireUser guarantees one
	data, err := p.uc.RequestDestination(c.Request.Context(), user.UserID, body)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusAccepted, data)
}
