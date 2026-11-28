package out

import (
	"context"
	"errors"

	"github.com/longtk26/travel-planning/backend/app/modules/account/domain/entity"
)

var ErrNotConfigured = errors.New("google sign-in is not configured")

// IGoogleOAuth is Google's OpenID Connect authorization-code flow with PKCE.
type IGoogleOAuth interface {
	Enabled() bool
	// AuthURL is where the browser goes to sign in.
	AuthURL(state, codeChallenge, nonce string) string
	// Exchange trades the code for the signed-in identity (the ID token's claims, checked for issuer, audience and
	// expiry; it comes straight from Google over TLS, so its signature need not be checked, per OpenID Connect).
	Exchange(ctx context.Context, code, codeVerifier string) (entity.Identity, error)
}
