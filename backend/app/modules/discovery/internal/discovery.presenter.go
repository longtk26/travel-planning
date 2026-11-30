package internal

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/app/middlewares"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	usecases "github.com/longtk26/travel-planning/backend/app/modules/discovery/internal/use-cases"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/pkg"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

type DiscoveryPresenter struct {
	uc usecases.IDiscoveryUseCases
}

func NewDiscoveryPresenter(uc usecases.IDiscoveryUseCases) *DiscoveryPresenter {
	return &DiscoveryPresenter{uc: uc}
}

// googleCaller attributes the Google calls of a request to its signed-in user, if any.
func googleCaller(c *gin.Context) context.Context {
	if user, ok := middlewares.CurrentUser(c); ok {
		return discoveryin.WithGoogleUser(c.Request.Context(), user.UserID)
	}
	return c.Request.Context()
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
	uri, err := p.uc.GetPlacePhotoURL(googleCaller(c), c.Param("id"), index, query.MaxWidth)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Header("Cache-Control", "public, max-age=3600")
	c.Redirect(http.StatusFound, uri)
}

func (p *DiscoveryPresenter) LookupDestination(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.DestinationLookupQueryDto](c)
	data, err := p.uc.LookupDestination(googleCaller(c), query.Q, query.Lang)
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

func (p *DiscoveryPresenter) ListMyDestinations(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.LangQueryDto](c)
	user, _ := middlewares.CurrentUser(c) // RequireUser guarantees one
	data, err := p.uc.ListMyDestinations(c.Request.Context(), user.UserID, query.Lang)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, data)
}

func (p *DiscoveryPresenter) OpenMyDestination(c *gin.Context) {
	user, _ := middlewares.CurrentUser(c)
	if err := p.uc.OpenMyDestination(c.Request.Context(), user.UserID, c.Param("slug")); err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (p *DiscoveryPresenter) ForgetMyDestination(c *gin.Context) {
	user, _ := middlewares.CurrentUser(c)
	if err := p.uc.ForgetMyDestination(c.Request.Context(), user.UserID, c.Param("slug")); err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
