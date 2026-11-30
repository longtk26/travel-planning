package middlewares

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// SessionCookie holds the signed-in user's session token (httpOnly, never readable by page scripts).
const SessionCookie = "tp_session"

const principalKey = "principal"

// Principal is the signed-in user of a request.
type Principal struct {
	UserID    string
	Email     string
	Name      string
	AvatarURL string
	IsAdmin   bool // listed in ADMIN_EMAILS
}

// SessionResolver turns a session token into the signed-in user. When the token was due for rotation it returns
// the replacement token, which the middleware sets as the new cookie. Implemented by the account module.
type SessionResolver interface {
	Resolve(ctx context.Context, token string) (p *Principal, rotated string, err error)
}

type SessionCookieSettings struct {
	MaxAge time.Duration
	Secure bool
}

// Session resolves the session cookie on every request; an unknown or expired token is cleared. Requests without a
// cookie cost nothing.
func Session(resolver SessionResolver, settings SessionCookieSettings) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(SessionCookie)
		if err != nil || token == "" || resolver == nil {
			c.Next()
			return
		}
		p, rotated, err := resolver.Resolve(c.Request.Context(), token)
		switch {
		case err != nil:
			// Database trouble: continue as anonymous rather than fail public pages.
		case p == nil:
			ClearSessionCookie(c, settings)
		default:
			c.Set(principalKey, p)
			if rotated != "" {
				SetSessionCookie(c, rotated, settings)
			}
		}
		c.Next()
	}
}

func SetSessionCookie(c *gin.Context, token string, settings SessionCookieSettings) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookie, token, int(settings.MaxAge.Seconds()), "/", "", settings.Secure, true)
}

func ClearSessionCookie(c *gin.Context, settings SessionCookieSettings) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookie, "", -1, "/", "", settings.Secure, true)
}

// CurrentUser returns the signed-in user, if any.
func CurrentUser(c *gin.Context) (*Principal, bool) {
	v, ok := c.Get(principalKey)
	if !ok {
		return nil, false
	}
	p, ok := v.(*Principal)
	return p, ok && p != nil
}

// RequireUser rejects requests without a signed-in user (401).
func RequireUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := CurrentUser(c); !ok {
			_ = c.Error(exceptions.ErrUnauthorized("Sign in with Google to continue", nil))
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireAdmin rejects everyone but the accounts listed in ADMIN_EMAILS (401 signed out, 403 otherwise).
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := CurrentUser(c)
		switch {
		case !ok:
			_ = c.Error(exceptions.ErrUnauthorized("Sign in with Google to continue", nil))
			c.Abort()
		case !p.IsAdmin:
			_ = c.Error(exceptions.ErrForbidden("Admins only", nil))
			c.Abort()
		default:
			c.Next()
		}
	}
}
