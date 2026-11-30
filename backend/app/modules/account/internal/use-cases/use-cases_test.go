package usecases

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/account/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/account/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/account/dto"
	"github.com/rs/zerolog"
)

var t0 = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

type fakeUsers struct {
	bySub map[string]*entity.User
	seen  []time.Time // days passed to TouchSeen
}

func (f *fakeUsers) TouchSeen(_ context.Context, id string, at, day time.Time) error {
	for _, u := range f.bySub {
		if u.ID == id {
			u.LastSeenAt = &at
		}
	}
	f.seen = append(f.seen, day)
	return nil
}

func (f *fakeUsers) UpsertGoogle(_ context.Context, id entity.Identity, _ time.Time) (*entity.User, error) {
	if u, ok := f.bySub[id.Sub]; ok {
		u.Name, u.Email = id.Name, id.Email
		return u, nil
	}
	u := &entity.User{ID: "user-" + id.Sub, GoogleSub: id.Sub, Email: id.Email, Name: id.Name}
	f.bySub[id.Sub] = u
	return u, nil
}

func (f *fakeUsers) FindByEmail(_ context.Context, email string) (*entity.User, error) {
	for _, u := range f.bySub {
		if strings.EqualFold(u.Email, email) {
			return u, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (f *fakeUsers) FindByID(_ context.Context, id string) (*entity.User, error) {
	for _, u := range f.bySub {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, domain.ErrNotFound
}

type fakeSessions struct{ rows []*entity.Session }

func (f *fakeSessions) Create(_ context.Context, s *entity.Session) error {
	c := *s
	c.ID = "s1"
	f.rows = append(f.rows, &c)
	return nil
}

func (f *fakeSessions) FindActive(_ context.Context, h string, now, grace time.Time) (*entity.Session, error) {
	for _, s := range f.rows {
		if s.RevokedAt != nil || !s.ExpiresAt.After(now) {
			continue
		}
		if s.TokenHash == h || (s.PreviousTokenHash != nil && *s.PreviousTokenHash == h && s.RotatedAt.After(grace)) {
			c := *s
			return &c, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (f *fakeSessions) Rotate(_ context.Context, id, old, nw string, now, exp time.Time) (bool, error) {
	for _, s := range f.rows {
		if s.ID == id && s.TokenHash == old {
			o := old
			s.PreviousTokenHash, s.TokenHash, s.RotatedAt, s.ExpiresAt = &o, nw, now, exp
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeSessions) Revoke(_ context.Context, h string, now time.Time) error {
	for _, s := range f.rows {
		if s.TokenHash == h || (s.PreviousTokenHash != nil && *s.PreviousTokenHash == h) {
			s.RevokedAt = &now
		}
	}
	return nil
}

type fakeGoogle struct {
	enabled bool
	id      entity.Identity
	gotCode string
}

func (f *fakeGoogle) Enabled() bool { return f.enabled }
func (f *fakeGoogle) AuthURL(state, challenge, nonce string) string {
	return "https://accounts.google.com/auth?" + url.Values{"state": {state}, "nonce": {nonce}, "challenge": {challenge}}.Encode()
}
func (f *fakeGoogle) Exchange(_ context.Context, code, _ string) (entity.Identity, error) {
	f.gotCode = code
	return f.id, nil
}

func newUC(g *fakeGoogle) (*AccountUseCases, *fakeSessions) {
	s := &fakeSessions{}
	now := t0
	uc := &AccountUseCases{users: &fakeUsers{bySub: map[string]*entity.User{}}, sessions: s, google: g, logger: zerolog.Nop(),
		settings: Settings{SessionMaxAge: 30 * 24 * time.Hour, RotateAfter: 24 * time.Hour, RotationGrace: 2 * time.Minute},
		now:      func() time.Time { return now }}
	return uc, s
}

func signIn(t *testing.T, uc *AccountUseCases, g *fakeGoogle, next string) string {
	t.Helper()
	redirect, flow, err := uc.StartGoogle(next)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(redirect)
	g.id.Nonce = u.Query().Get("nonce")
	token, gotNext, err := uc.FinishGoogle(context.Background(), dto.CallbackQueryDto{Code: "c", State: u.Query().Get("state")}, flow, "ua")
	if err != nil {
		t.Fatal(err)
	}
	if gotNext != SafeNext(next) {
		t.Fatalf("next = %q", gotNext)
	}
	return token
}

func TestGoogleSignInAndSessionRotation(t *testing.T) {
	g := &fakeGoogle{enabled: true, id: entity.Identity{Sub: "g1", Email: "an@example.com", EmailVerified: true, Name: "An"}}
	uc, _ := newUC(g)
	token := signIn(t, uc, g, "/en/trips")
	ctx := context.Background()

	p, rotated, err := uc.Resolve(ctx, token)
	if err != nil || p == nil || p.Name != "An" || rotated != "" {
		t.Fatalf("fresh session: %+v %q %v", p, rotated, err)
	}
	uc.now = func() time.Time { return t0.Add(25 * time.Hour) }
	p, rotated, _ = uc.Resolve(ctx, token)
	if p == nil || rotated == "" || rotated == token {
		t.Fatalf("a day-old token rotates: %q", rotated)
	}
	// A parallel request still carrying the old token within the grace window keeps working, without rotating again.
	if p, again, _ := uc.Resolve(ctx, token); p == nil || again != "" {
		t.Fatalf("grace: %+v %q", p, again)
	}
	uc.now = func() time.Time { return t0.Add(25*time.Hour + 3*time.Minute) }
	if p, _, _ := uc.Resolve(ctx, token); p != nil {
		t.Fatal("the old token stops working after the grace window")
	}
	if p, _, _ := uc.Resolve(ctx, rotated); p == nil {
		t.Fatal("the new token works")
	}
	if err := uc.Logout(ctx, rotated); err != nil {
		t.Fatal(err)
	}
	if p, _, _ := uc.Resolve(ctx, rotated); p != nil {
		t.Fatal("signed out")
	}
}

func TestSignInRejectsForgedOrUnverified(t *testing.T) {
	g := &fakeGoogle{enabled: true, id: entity.Identity{Sub: "g1", EmailVerified: true}}
	uc, sessions := newUC(g)
	redirect, flow, _ := uc.StartGoogle("/")
	u, _ := url.Parse(redirect)
	state := u.Query().Get("state")
	ctx := context.Background()

	if _, _, err := uc.FinishGoogle(ctx, dto.CallbackQueryDto{Code: "c", State: "other"}, flow, ""); err == nil {
		t.Error("state mismatch must fail")
	}
	g.id.Nonce = "replayed"
	if _, _, err := uc.FinishGoogle(ctx, dto.CallbackQueryDto{Code: "c", State: state}, flow, ""); err == nil {
		t.Error("nonce mismatch must fail")
	}
	g.id.Nonce, g.id.EmailVerified = u.Query().Get("nonce"), false
	if _, _, err := uc.FinishGoogle(ctx, dto.CallbackQueryDto{Code: "c", State: state}, flow, ""); err == nil {
		t.Error("unverified email must fail")
	}
	if len(sessions.rows) != 0 {
		t.Fatal("no session on failure")
	}
	if _, _, err := (&AccountUseCases{google: &fakeGoogle{}}).StartGoogle("/"); err == nil {
		t.Error("without a client id sign-in is not configured")
	}
}

func TestSafeNext(t *testing.T) {
	for in, want := range map[string]string{
		"/chuyen-di/1": "/chuyen-di/1", "": "/", "//evil.com": "/", "/\\evil.com": "/", "https://evil.com": "/",
		"/a\r\nSet-Cookie: x": "/", "/" + strings.Repeat("a", 600): "/",
	} {
		if got := SafeNext(in); got != want {
			t.Errorf("SafeNext(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAdminsAreTheListedEmails(t *testing.T) {
	for email, want := range map[string]bool{"Boss@Example.com": true, "boss@example.com.evil.test": false, "other@example.com": false, "": false} {
		g := &fakeGoogle{enabled: true, id: entity.Identity{Sub: "1", Email: email, EmailVerified: true}}
		uc, _ := newUC(g)
		if p, _, _ := uc.Resolve(context.Background(), signIn(t, uc, g, "/")); p == nil || p.IsAdmin {
			t.Fatalf("%q: nobody is an admin without a list: %+v", email, p)
		}
		uc.settings.AdminEmails = []string{"boss@example.com"}
		p, _, err := uc.Resolve(context.Background(), signIn(t, uc, g, "/"))
		if err != nil || p.IsAdmin != want || uc.Me(context.Background(), p).User.IsAdmin != want {
			t.Fatalf("%q: admin = %v, want %v (%v)", email, p.IsAdmin, want, err)
		}
	}
}

func TestSeenIsRecordedEveryFewMinutesWithTheVietnameseDay(t *testing.T) {
	g := &fakeGoogle{enabled: true, id: entity.Identity{Sub: "1", Email: "a@example.com", EmailVerified: true}}
	uc, _ := newUC(g)
	users := uc.users.(*fakeUsers)
	token := signIn(t, uc, g, "/")
	start := time.Date(2026, 12, 1, 16, 58, 0, 0, time.UTC) // 23:58 in Vietnam
	for _, after := range []time.Duration{0, time.Minute, 4 * time.Minute, 5 * time.Minute, 6 * time.Minute} {
		uc.now = func() time.Time { return start.Add(after) }
		if p, _, err := uc.Resolve(context.Background(), token); p == nil || err != nil {
			t.Fatalf("resolve: %v %v", p, err)
		}
	}
	if len(users.seen) != 2 || users.seen[0].Format("01-02") != "12-01" || users.seen[1].Format("01-02") != "12-02" {
		t.Fatalf("seen = %v", users.seen)
	}
}
