package internal

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/app/middlewares"
	"github.com/longtk26/travel-planning/backend/app/modules/account/dto"
	usecases "github.com/longtk26/travel-planning/backend/app/modules/account/internal/use-cases"
	"github.com/longtk26/travel-planning/backend/configs"
	"github.com/longtk26/travel-planning/backend/pkg"
)

const (
	flowCookie     = "tp_oauth"
	flowCookiePath = "/api/v1/auth/google"
	flowCookieAge  = 600 // seconds to complete the Google screen
)

type AccountPresenter struct {
	uc       usecases.IAccountUseCases
	settings middlewares.SessionCookieSettings
	secure   bool
}

func NewAccountPresenter(uc usecases.IAccountUseCases, cfg *configs.Config) *AccountPresenter {
	return &AccountPresenter{
		uc:       uc,
		settings: middlewares.SessionCookieSettings{MaxAge: cfg.Auth.SessionMaxAge, Secure: cfg.Auth.CookieSecure},
		secure:   cfg.Auth.CookieSecure,
	}
}

// StartGoogle sends the browser to Google; the flow cookie ties the callback to this browser (CSRF + PKCE).
func (p *AccountPresenter) StartGoogle(c *gin.Context) {
	q, _ := pkg.GetQuery[dto.StartQueryDto](c)
	redirect, flow, err := p.uc.StartGoogle(q.Next)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(flowCookie, flow, flowCookieAge, flowCookiePath, "", p.secure, true)
	c.Header("Cache-Control", "no-store")
	c.Redirect(http.StatusFound, redirect)
}

// GoogleCallback finishes sign-in and returns the browser to where it started (with ?auth=failed on failure).
func (p *AccountPresenter) GoogleCallback(c *gin.Context) {
	q, _ := pkg.GetQuery[dto.CallbackQueryDto](c)
	flow, _ := c.Cookie(flowCookie)
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(flowCookie, "", -1, flowCookiePath, "", p.secure, true)
	token, next, err := p.uc.FinishGoogle(c.Request.Context(), q, flow, c.Request.UserAgent())
	c.Header("Cache-Control", "no-store")
	if err != nil {
		c.Redirect(http.StatusFound, withQuery(next, "auth", "failed"))
		return
	}
	middlewares.SetSessionCookie(c, token, p.settings)
	c.Redirect(http.StatusFound, next)
}

func withQuery(path, key, value string) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + url.QueryEscape(key) + "=" + url.QueryEscape(value)
}

func (p *AccountPresenter) Me(c *gin.Context) {
	user, _ := middlewares.CurrentUser(c)
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, p.uc.Me(c.Request.Context(), user))
}

func (p *AccountPresenter) Logout(c *gin.Context) {
	token, _ := c.Cookie(middlewares.SessionCookie)
	if err := p.uc.Logout(c.Request.Context(), token); err != nil {
		_ = c.Error(err)
		return
	}
	middlewares.ClearSessionCookie(c, p.settings)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
