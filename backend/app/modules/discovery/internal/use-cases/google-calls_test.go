package usecases

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

func (f *fixture) used(sku discoveryout.SKU, calls int) {
	f.usage.calls[rules.GoogleBillingDay(f.uc.now()).Format("2006-01-02")+"|"+string(sku)] = calls
}

func (f *fixture) refusals(sku discoveryout.SKU) int {
	return f.usage.refused[rules.GoogleBillingDay(f.uc.now()).Format("2006-01-02")+"|"+string(sku)]
}

func requireLimit(t *testing.T, err error, code, resetAt string) {
	t.Helper()
	var app *exceptions.AppError
	if !errors.As(err, &app) || app.Status != http.StatusTooManyRequests || app.Code != code {
		t.Fatalf("err = %v (%+v), want %s", err, app, code)
	}
	if got, _ := app.Details["reset_at"].(string); got != resetAt {
		t.Fatalf("reset_at = %q, want %q", got, resetAt)
	}
}

// testNow is 29 November 18:00 in Google's billing timezone.
const (
	dayReset   = "2026-11-30T08:00:00Z"
	monthReset = "2026-12-01T08:00:00Z"
)

func TestSearchOverTheLimitIsAnError(t *testing.T) {
	f := newFixture()
	f.used(discoveryout.SKUGeocoding, 400)
	_, err := f.uc.LookupDestination(ctx, "Bến Tre", "vi")
	requireLimit(t, err, "GOOGLE_DAILY_LIMIT", dayReset)

	f.used(discoveryout.SKUGeocoding, 9500) // both reached: the month is what matters
	_, err = f.uc.LookupDestination(ctx, "Bến Tre", "vi")
	requireLimit(t, err, "GOOGLE_MONTHLY_LIMIT", monthReset)
	if f.geocoder.calls != 0 || f.refusals(discoveryout.SKUGeocoding) != 2 || len(f.usage.log) != 0 {
		t.Fatalf("Google must not be called: %d calls, %d refusals, log %+v", f.geocoder.calls, f.refusals(discoveryout.SKUGeocoding), f.usage.log)
	}

	// What we already know never needs Google.
	if out, err := f.uc.LookupDestination(ctx, "đà lạt", "vi"); err != nil || len(out.Destinations) != 1 {
		t.Fatalf("known destination: %+v %v", out, err)
	}
	// A new billing month, and it works again.
	f.uc.now = func() time.Time { return time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC) }
	f.geocoder.byQuery["Bến Tre"] = benTre
	if out, err := f.uc.LookupDestination(ctx, "Bến Tre", "vi"); err != nil || out.Area == nil {
		t.Fatalf("after the reset: %+v %v", out, err)
	}
}

func TestGooglesOwnLimitIsAnErrorToo(t *testing.T) {
	f := newFixture()
	f.geocoder.err = &discoveryout.GoogleError{Code: "OVER_QUERY_LIMIT", Limited: true}
	_, err := f.uc.LookupDestination(ctx, "Bến Tre", "vi")
	requireLimit(t, err, "GOOGLE_LIMIT", "")
	if l := f.usage.log; len(l) != 1 || l[0].Outcome != entity.GoogleCallLimited || l[0].ErrorCode != "OVER_QUERY_LIMIT" {
		t.Fatalf("log = %+v", l)
	}
	// Any other failure is not a limit: the search still answers.
	f.geocoder.err = &discoveryout.GoogleError{Code: "REQUEST_DENIED"}
	if out, err := f.uc.LookupDestination(ctx, "Bến Tre", "vi"); err != nil || out.MapSearch {
		t.Fatalf("outage: %+v %v", out, err)
	}
	if l := f.usage.log; l[1].Outcome != entity.GoogleCallError || l[1].ErrorCode != "REQUEST_DENIED" {
		t.Fatalf("log = %+v", l)
	}
}

func TestDiscoveryStopsAtGooglesOwnLimit(t *testing.T) {
	f := newFixture()
	f.google.err = &discoveryout.GoogleError{Code: "HTTP_429", Limited: true}
	res, err := f.uc.DiscoverPlaces(ctx, "da-lat", true)
	if err != nil || res.StoppedByQuota == "" || f.google.calls != 1 || f.destinations.byID["dest-da-lat"].PlacesDiscoveredAt != nil {
		t.Fatalf("%+v %v after %d calls", res, err, f.google.calls)
	}
}

func TestPhotoOverTheLimitIsAnError(t *testing.T) {
	f := newFixture()
	id := "8f5c2a52-1d1e-4f43-9a51-0d3b4b1b7a11"
	f.addPlace(id, "g-1", entity.CategoryCafe)
	f.places.snapshots[id] = &entity.GoogleSnapshot{Photos: []entity.PhotoRef{{Name: "p"}}, ExpiresAt: testNow.Add(time.Hour)}
	f.used(discoveryout.SKUPlacePhoto, 950)
	_, err := f.uc.GetPlacePhotoURL(ctx, id, 0, 0)
	requireLimit(t, err, "GOOGLE_MONTHLY_LIMIT", monthReset)
	if f.google.calls != 0 {
		t.Fatal("Google was called")
	}
	f.used(discoveryout.SKUPlacePhoto, 0)
	if _, err := f.uc.GetPlacePhotoURL(discoveryin.WithGoogleUser(ctx, "user-1"), id, 0, 0); err != nil {
		t.Fatal(err)
	}
	if l := f.usage.log; len(l) != 1 || l[0].Purpose != "photo" || l[0].UserID != "user-1" {
		t.Fatalf("log = %+v", l)
	}
}

func TestNewDestinationNeedsRoomForAllItsCalls(t *testing.T) {
	f := newFixture()
	f.geocoder.byQuery["Bến Tre"] = benTre
	if _, err := f.uc.LookupDestination(ctx, "Bến Tre", "vi"); err != nil {
		t.Fatal(err)
	}
	ask := func() error {
		_, err := f.uc.RequestDestination(ctx, "user-1", dto.RequestDestinationDto{PlaceID: "g-ben-tre"})
		return err
	}
	f.uc.settings.DailyCallBudget = 0
	f.used(discoveryout.SKUTextSearchEnterprise, 944) // 6 left, 7 needed
	requireLimit(t, ask(), "GOOGLE_MONTHLY_LIMIT", monthReset)
	f.uc.settings.DailyCallBudget = 100
	f.used(discoveryout.SKUTextSearchEnterprise, 50)
	f.used(discoveryout.SKUPlacePhoto, 44) // the Places calls share the day's budget: 6 left
	requireLimit(t, ask(), "GOOGLE_DAILY_LIMIT", dayReset)
	if len(f.destinations.requests) != 0 || f.destinations.byID["dest-ben-tre"] != nil || len(f.destinations.opened) != 0 {
		t.Fatal("nothing may be created")
	}
	f.used(discoveryout.SKUPlacePhoto, 43) // exactly 7 left
	f.used(discoveryout.SKUGeocoding, 400) // another budget
	if err := ask(); err != nil {
		t.Fatal(err)
	}

	// A failed one is not queued again without room either; a ready one needs none.
	f.destinations.requests["dest-ben-tre"].PrepState = entity.PrepFailed
	f.used(discoveryout.SKUTextSearchEnterprise, 944)
	requireLimit(t, ask(), "GOOGLE_MONTHLY_LIMIT", monthReset)
	if s := f.destinations.requests["dest-ben-tre"].PrepState; s != entity.PrepFailed {
		t.Fatalf("state = %s", s)
	}
	f.destinations.requests["dest-ben-tre"].PrepState = entity.PrepReady
	if err := ask(); err != nil {
		t.Fatal(err)
	}
}

func TestRetriesCountAgainstTheLimit(t *testing.T) {
	f := newFixture()
	f.geocoder.byQuery["Bến Tre"] = benTre
	f.geocoder.retries = 2
	if _, err := f.uc.LookupDestination(ctx, "Bến Tre", "vi"); err != nil {
		t.Fatal(err)
	}
	if n := f.usage.count(discoveryout.SKUGeocoding); n != 3 || f.usage.log[0].Attempts != 3 {
		t.Fatalf("3 calls to Google, %d counted, %+v", n, f.usage.log)
	}
	f.used(discoveryout.SKUGeocoding, 399)
	f.geocoder.calls = 0
	_, err := f.uc.LookupDestination(ctx, "Côn Đảo", "vi")
	requireLimit(t, err, "GOOGLE_DAILY_LIMIT", dayReset)
	if f.geocoder.calls != 1 || f.usage.count(discoveryout.SKUGeocoding) != 400 {
		t.Fatalf("the limit stops the retries: %d calls, %d counted", f.geocoder.calls, f.usage.count(discoveryout.SKUGeocoding))
	}
	if l := f.usage.log[1]; l.Outcome != entity.GoogleCallError || l.ErrorCode != "RETRY_REFUSED" || l.Attempts != 1 {
		t.Fatalf("log = %+v", l)
	}
}

func TestCallsAreLoggedWithWhyAndWhoButNotWhat(t *testing.T) {
	f := newFixture()
	f.geocoder.byQuery["Bến Tre"] = benTre
	if _, err := f.uc.LookupDestination(discoveryin.WithGoogleUser(ctx, "user-1"), "Bến Tre", "vi"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.uc.RequestDestination(ctx, "user-1", dto.RequestDestinationDto{PlaceID: "g-ben-tre"}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.uc.PrepareDestinations(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := f.uc.DiscoverPlaces(ctx, "", true); err != nil {
		t.Fatal(err)
	}
	f.addPlace("p", "g-p", entity.CategoryCafe)
	if _, err := f.uc.SyncGoogleSnapshots(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := f.uc.SearchBusinesses(discoveryin.WithGooglePurpose(ctx, discoveryin.PurposeStays), "dest-da-lat", "x", 5); err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, c := range f.usage.log {
		got[c.Purpose]++
		if (c.UserID != "") != (c.Purpose == "lookup") {
			t.Fatalf("only the traveller's own call is theirs: %+v", c)
		}
	}
	n := len(rules.DiscoveryQueries)
	for purpose, want := range map[string]int{"lookup": 1, "requested": n, "discovery": n, "sync": 1, "stays": 1} {
		if got[purpose] != want {
			t.Errorf("%s: %d calls, want %d (%v)", purpose, got[purpose], want, got)
		}
	}
	if len(got) != 5 {
		t.Errorf("purposes = %v", got)
	}
}

func TestUsageReportShowsWhatIsBlocked(t *testing.T) {
	f := newFixture()
	f.used(discoveryout.SKUTextSearchEnterprise, 950)
	f.used(discoveryout.SKUGeocoding, 400)
	f.uc.settings.DailyCallBudget = 0
	_, _ = f.uc.LookupDestination(ctx, "Bến Tre", "vi")
	r, err := f.uc.GoogleUsageReport(ctx)
	if err != nil || r.DayResetsAt.UTC().Format(time.RFC3339) != dayReset || r.MonthResetsAt.UTC().Format(time.RFC3339) != monthReset {
		t.Fatalf("report = %+v %v", r, err)
	}
	want := map[string]string{"places.text_search.enterprise": "monthly", "geocoding.request": "daily", "places.photo": "", "places.details.enterprise": ""}
	for _, s := range r.SKUs {
		if s.BlockedBy != want[s.SKU] {
			t.Errorf("%s blocked by %q", s.SKU, s.BlockedBy)
		}
	}
	for _, b := range r.DailyBudgets {
		if (b.Family == "places" && (b.Calls != 950 || b.Budget != 0)) || (b.Family == "geocoding" && (b.Calls != 400 || b.Budget != 400)) {
			t.Errorf("budget = %+v", b)
		}
	}
	if len(r.SKUs) != 4 || len(r.DailyBudgets) != 2 {
		t.Fatalf("report = %+v", r)
	}
}
