package middlewares

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

type fakeResolver map[string]*Principal

func (f fakeResolver) Resolve(_ context.Context, token string) (*Principal, string, error) {
	return f[token], "", nil
}

type recorded struct {
	method, route string
	status        int
}

type fakeRecorder struct{ rows []recorded }

func (f *fakeRecorder) Record(method, route string, status int, _ time.Duration) {
	f.rows = append(f.rows, recorded{method, route, status})
}

func TestRequireAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(ErrorMiddleware(), Session(fakeResolver{"boss": {UserID: "1", IsAdmin: true}, "user": {UserID: "2"}}, SessionCookieSettings{}))
	ran := 0
	r.GET("/x", RequireAdmin(), func(c *gin.Context) { ran++; c.Status(http.StatusOK) })
	for token, want := range map[string]int{"": 401, "unknown": 401, "user": 403, "boss": 200} {
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		if token != "" {
			req.AddCookie(&http.Cookie{Name: SessionCookie, Value: token})
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Errorf("%q: %d, want %d", token, w.Code, want)
		}
	}
	if ran != 1 {
		t.Fatalf("the handler ran %d times", ran)
	}
}

func TestRequestStatsRecordsPatternsNotPaths(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := &fakeRecorder{}
	r := gin.New()
	r.Use(gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, _ any) { c.AbortWithStatus(500) }), RequestStats(rec), ErrorMiddleware())
	r.GET("/api/v1/trips/:id", func(c *gin.Context) {
		switch c.Param("id") {
		case "missing":
			_ = c.Error(exceptions.ErrNotFound("no", nil))
		case "panic":
			panic("boom")
		}
	})
	r.GET("/api/v1/admin/users", func(c *gin.Context) {})
	for _, u := range []string{"/api/v1/trips/secret-id", "/api/v1/trips/missing", "/api/v1/trips/panic", "/wp-login.php?q=private", "/api/v1/admin/users"} {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, u, nil))
	}
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("BREW", "/x", nil))
	want := []recorded{{"GET", "/api/v1/trips/:id", 200}, {"GET", "/api/v1/trips/:id", 404}, {"GET", "/api/v1/trips/:id", 500}, {"GET", "(no route)", 404}, {"OTHER", "(no route)", 404}}
	if len(rec.rows) != len(want) {
		t.Fatalf("rows = %+v", rec.rows)
	}
	for i := range want {
		if rec.rows[i] != want[i] {
			t.Errorf("row %d = %+v, want %+v", i, rec.rows[i], want[i])
		}
	}
}

func TestErrorsCarryTheirDetails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(ErrorMiddleware())
	r.GET("/limit", func(c *gin.Context) {
		e := exceptions.NewException(429, "GOOGLE_DAILY_LIMIT", "limit", nil)
		e.Details = map[string]any{"reset_at": "2026-12-01T08:00:00Z"}
		_ = c.Error(e)
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/limit", nil))
	if want := `{"code":"GOOGLE_DAILY_LIMIT","details":{"reset_at":"2026-12-01T08:00:00Z"},"message":"limit"}`; w.Code != 429 || w.Body.String() != want {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
}
