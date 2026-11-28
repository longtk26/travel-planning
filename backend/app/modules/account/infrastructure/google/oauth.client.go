package google

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/account/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/account/ports/out"
	"github.com/longtk26/travel-planning/backend/configs"
)

const (
	authEndpoint  = "https://accounts.google.com/o/oauth2/v2/auth"
	tokenEndpoint = "https://oauth2.googleapis.com/token"
)

var _ out.IGoogleOAuth = (*OAuthClient)(nil)

type OAuthClient struct {
	clientID     string
	clientSecret string
	redirectURI  string
	tokenURL     string
	http         *http.Client
	now          func() time.Time
}

func NewOAuthClient(cfg *configs.Config) out.IGoogleOAuth {
	return &OAuthClient{
		clientID:     cfg.Auth.GoogleClientID,
		clientSecret: cfg.Auth.GoogleClientSecret,
		redirectURI:  strings.TrimRight(cfg.Auth.AppBaseURL, "/") + "/api/v1/auth/google/callback",
		tokenURL:     tokenEndpoint,
		http:         &http.Client{Timeout: 10 * time.Second},
		now:          time.Now,
	}
}

func (c *OAuthClient) Enabled() bool { return c.clientID != "" && c.clientSecret != "" }

func (c *OAuthClient) AuthURL(state, codeChallenge, nonce string) string {
	q := url.Values{
		"client_id":             {c.clientID},
		"redirect_uri":          {c.redirectURI},
		"response_type":         {"code"},
		"scope":                 {"openid email profile"},
		"state":                 {state},
		"nonce":                 {nonce},
		"code_challenge":        {codeChallenge},
		"code_challenge_method": {"S256"},
		"prompt":                {"select_account"},
	}
	return authEndpoint + "?" + q.Encode()
}

func (c *OAuthClient) Exchange(ctx context.Context, code, codeVerifier string) (entity.Identity, error) {
	if !c.Enabled() {
		return entity.Identity{}, out.ErrNotConfigured
	}
	form := url.Values{
		"code": {code}, "client_id": {c.clientID}, "client_secret": {c.clientSecret},
		"redirect_uri": {c.redirectURI}, "grant_type": {"authorization_code"}, "code_verifier": {codeVerifier},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return entity.Identity{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.http.Do(req)
	if err != nil {
		return entity.Identity{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return entity.Identity{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return entity.Identity{}, fmt.Errorf("google token endpoint: HTTP %d", resp.StatusCode)
	}
	var tok struct {
		IDToken string `json:"id_token"`
	}
	if err := json.Unmarshal(body, &tok); err != nil || tok.IDToken == "" {
		return entity.Identity{}, errors.New("google token endpoint: no id_token")
	}
	return c.parseIDToken(tok.IDToken)
}

// parseIDToken reads and checks the claims of an ID token received directly from Google's token endpoint.
func (c *OAuthClient) parseIDToken(token string) (entity.Identity, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return entity.Identity{}, errors.New("id_token: malformed")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return entity.Identity{}, fmt.Errorf("id_token: %w", err)
	}
	var claims struct {
		Iss           string `json:"iss"`
		Aud           string `json:"aud"`
		Exp           int64  `json:"exp"`
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
		Locale        string `json:"locale"`
		Nonce         string `json:"nonce"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return entity.Identity{}, fmt.Errorf("id_token: %w", err)
	}
	switch {
	case claims.Iss != "https://accounts.google.com" && claims.Iss != "accounts.google.com":
		return entity.Identity{}, errors.New("id_token: wrong issuer")
	case claims.Aud != c.clientID:
		return entity.Identity{}, errors.New("id_token: wrong audience")
	case c.now().Unix() >= claims.Exp:
		return entity.Identity{}, errors.New("id_token: expired")
	case claims.Sub == "":
		return entity.Identity{}, errors.New("id_token: no subject")
	}
	return entity.Identity{
		Sub: claims.Sub, Email: claims.Email, EmailVerified: claims.EmailVerified, Name: claims.Name,
		Picture: claims.Picture, Locale: claims.Locale, Nonce: claims.Nonce,
	}, nil
}
