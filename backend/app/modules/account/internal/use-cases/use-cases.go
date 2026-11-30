package usecases

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/longtk26/travel-planning/backend/app/middlewares"
	"github.com/longtk26/travel-planning/backend/app/modules/account/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/account/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/account/dto"
	accountin "github.com/longtk26/travel-planning/backend/app/modules/account/ports/in"
	accountout "github.com/longtk26/travel-planning/backend/app/modules/account/ports/out"
	"github.com/longtk26/travel-planning/backend/configs"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
	"github.com/longtk26/travel-planning/backend/pkg/vntime"
	"github.com/rs/zerolog"
)

// IAccountUseCases is what the HTTP presenter needs.
type IAccountUseCases interface {
	// StartGoogle returns Google's sign-in URL and the value of the short-lived flow cookie (state, PKCE verifier,
	// nonce and where to return).
	StartGoogle(next string) (redirect, flowCookie string, err error)
	// FinishGoogle completes the sign-in and returns the new session token and where to send the browser.
	FinishGoogle(ctx context.Context, q dto.CallbackQueryDto, flowCookie, userAgent string) (token, next string, err error)
	Me(ctx context.Context, p *middlewares.Principal) dto.MeDto
	Logout(ctx context.Context, token string) error
}

var (
	_ IAccountUseCases            = (*AccountUseCases)(nil)
	_ middlewares.SessionResolver = (*AccountUseCases)(nil)
	_ accountin.IUserDirectory    = (*AccountUseCases)(nil)
)

// seenInterval is how often an active user's "last seen" is written.
const seenInterval = 5 * time.Minute

type Settings struct {
	SessionMaxAge time.Duration
	RotateAfter   time.Duration
	RotationGrace time.Duration // the previous token keeps working this long after a rotation
	AdminEmails   []string      // lower case
}

type AccountUseCases struct {
	users    domain.IUserRepository
	sessions domain.ISessionRepository
	google   accountout.IGoogleOAuth
	settings Settings
	logger   zerolog.Logger
	now      func() time.Time
}

func NewAccountUseCases(users domain.IUserRepository, sessions domain.ISessionRepository, google accountout.IGoogleOAuth,
	cfg *configs.Config, logger zerolog.Logger) *AccountUseCases {
	return &AccountUseCases{
		users: users, sessions: sessions, google: google, logger: logger, now: time.Now,
		settings: Settings{SessionMaxAge: cfg.Auth.SessionMaxAge, RotateAfter: cfg.Auth.SessionRotateAfter, RotationGrace: 2 * time.Minute, AdminEmails: cfg.Auth.AdminEmails},
	}
}

func randomToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand never fails on supported platforms
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func pkceChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// SafeNext keeps a post-login redirect on our own site: a path, never another origin ("//evil", "/\\evil", "https:").
func SafeNext(next string) string {
	if next == "" || len(next) > 500 || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") ||
		strings.HasPrefix(next, "/\\") || strings.ContainsAny(next, "\r\n\t") {
		return "/"
	}
	return next
}

const flowSep = "~"

func (uc *AccountUseCases) StartGoogle(next string) (string, string, error) {
	if !uc.google.Enabled() {
		return "", "", exceptions.ErrServiceUnavailable("Google sign-in is not configured yet", accountout.ErrNotConfigured)
	}
	state, verifier, nonce := randomToken(24), randomToken(48), randomToken(24)
	flow := strings.Join([]string{state, verifier, nonce, base64.RawURLEncoding.EncodeToString([]byte(SafeNext(next)))}, flowSep)
	return uc.google.AuthURL(state, pkceChallenge(verifier), nonce), flow, nil
}

func (uc *AccountUseCases) FinishGoogle(ctx context.Context, q dto.CallbackQueryDto, flowCookie, userAgent string) (string, string, error) {
	parts := strings.Split(flowCookie, flowSep)
	next := "/"
	if len(parts) == 4 {
		if b, err := base64.RawURLEncoding.DecodeString(parts[3]); err == nil {
			next = SafeNext(string(b))
		}
	}
	if len(parts) != 4 || q.State == "" || q.State != parts[0] {
		return "", next, exceptions.ErrBadRequest("sign-in expired or was started elsewhere; try again", nil)
	}
	if q.Error != "" || q.Code == "" {
		return "", next, exceptions.ErrBadRequest("sign-in was cancelled", nil)
	}
	id, err := uc.google.Exchange(ctx, q.Code, parts[1])
	if err != nil {
		uc.logger.Warn().Err(err).Msg("google sign-in failed")
		return "", next, exceptions.ErrBadRequest("Google sign-in failed", err)
	}
	if id.Nonce != parts[2] {
		return "", next, exceptions.ErrBadRequest("Google sign-in failed", errors.New("nonce mismatch"))
	}
	if !id.EmailVerified {
		return "", next, exceptions.ErrForbidden("this Google account's email is not verified", nil)
	}
	now := uc.now()
	user, err := uc.users.UpsertGoogle(ctx, id, now)
	if err != nil {
		return "", next, exceptions.ErrInternalServerError("Failed to save the account", err)
	}
	token := randomToken(32)
	if len(userAgent) > 300 {
		userAgent = userAgent[:300]
	}
	err = uc.sessions.Create(ctx, &entity.Session{UserID: user.ID, TokenHash: hashToken(token), RotatedAt: now,
		ExpiresAt: now.Add(uc.settings.SessionMaxAge), UserAgent: userAgent})
	if err != nil {
		return "", next, exceptions.ErrInternalServerError("Failed to start the session", err)
	}
	return token, next, nil
}

// Resolve implements middlewares.SessionResolver: the session's user, rotating a token older than RotateAfter.
func (uc *AccountUseCases) Resolve(ctx context.Context, token string) (*middlewares.Principal, string, error) {
	now := uc.now()
	hash := hashToken(token)
	s, err := uc.sessions.FindActive(ctx, hash, now, now.Add(-uc.settings.RotationGrace))
	if errors.Is(err, domain.ErrNotFound) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	user, err := uc.users.FindByID(ctx, s.UserID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	p := &middlewares.Principal{
		UserID: user.ID, Email: user.Email, Name: user.Name, AvatarURL: user.AvatarURL,
		IsAdmin: slices.Contains(uc.settings.AdminEmails, strings.ToLower(user.Email)),
	}
	if user.LastSeenAt == nil || now.Sub(*user.LastSeenAt) >= seenInterval {
		if err := uc.users.TouchSeen(ctx, user.ID, now, vntime.Today(now)); err != nil {
			uc.logger.Warn().Err(err).Msg("recording activity failed")
		}
	}
	rotated := ""
	if s.TokenHash == hash && now.Sub(s.RotatedAt) >= uc.settings.RotateAfter {
		next := randomToken(32)
		ok, err := uc.sessions.Rotate(ctx, s.ID, hash, hashToken(next), now, now.Add(uc.settings.SessionMaxAge))
		if err != nil {
			uc.logger.Warn().Err(err).Msg("session rotation failed")
		} else if ok {
			rotated = next
		}
	}
	return p, rotated, nil
}

func (uc *AccountUseCases) Me(_ context.Context, p *middlewares.Principal) dto.MeDto {
	out := dto.MeDto{GoogleEnabled: uc.google.Enabled()}
	if p != nil {
		out.User = &dto.UserDto{ID: p.UserID, Name: p.Name, Email: p.Email, AvatarURL: p.AvatarURL, IsAdmin: p.IsAdmin}
	}
	return out
}

func (uc *AccountUseCases) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	if err := uc.sessions.Revoke(ctx, hashToken(token), uc.now()); err != nil {
		return exceptions.ErrInternalServerError("Failed to sign out", err)
	}
	return nil
}

// FindByEmail implements accountin.IUserDirectory.
func (uc *AccountUseCases) FindByEmail(ctx context.Context, email string) (*accountin.UserRef, error) {
	u, err := uc.users.FindByEmail(ctx, strings.TrimSpace(email))
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &accountin.UserRef{ID: u.ID, Name: u.Name, Email: u.Email, AvatarURL: u.AvatarURL}, nil
}
