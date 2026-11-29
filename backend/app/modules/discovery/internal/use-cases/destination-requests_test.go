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

var benTre = &discoveryout.GeocodeResult{
	PlaceID: "g-ben-tre", Name: "Bến Tre", Province: "Vĩnh Long", Types: []string{"locality", "political"},
	Center:   entity.GeoPoint{Lat: 10.24, Lng: 106.37},
	Viewport: entity.GeoBounds{Low: entity.GeoPoint{Lat: 10.19, Lng: 106.31}, High: entity.GeoPoint{Lat: 10.30, Lng: 106.42}},
}

func httpStatus(err error) int {
	var app *exceptions.AppError
	if errors.As(err, &app) {
		return app.Status
	}
	return 0
}

func benTreQuery(category entity.PlaceCategory) string {
	for _, q := range rules.DiscoveryQueries {
		if q.Category == category {
			return q.Query + " ở Bến Tre"
		}
	}
	panic("no query")
}

func TestLookupFindsKnownDestinationsWithoutGoogle(t *testing.T) {
	f := newFixture()
	out, err := f.uc.LookupDestination(ctx, "da lat", "vi")
	if err != nil || len(out.Destinations) != 1 || out.Destinations[0].Slug != "da-lat" || out.Area != nil {
		t.Fatalf("lookup = %+v %v", out, err)
	}
	if f.geocoder.calls != 0 {
		t.Fatal("a name we know never calls Google")
	}
	if _, err := f.uc.LookupDestination(ctx, "x", "vi"); httpStatus(err) != http.StatusBadRequest {
		t.Fatalf("too short: %v", err)
	}
}

func TestLookupGeocodesOnceAndLandmarksLeadToTheirDestination(t *testing.T) {
	f := newFixture()
	f.geocoder.byQuery["Bến Tre"] = benTre
	out, err := f.uc.LookupDestination(ctx, "Bến Tre", "vi")
	if err != nil || out.Area == nil || out.Area.PlaceID != "g-ben-tre" || out.Area.Name != "Bến Tre" || len(out.Destinations) != 0 {
		t.Fatalf("lookup = %+v %v", out, err)
	}
	if _, err := f.uc.LookupDestination(ctx, "ben tre", "vi"); err != nil || f.geocoder.calls != 1 || f.usage.count(discoveryout.SKUGeocoding) != 1 {
		t.Fatalf("the same search is cached: %d calls (%v)", f.geocoder.calls, err)
	}

	// A landmark inside Đà Lạt's area leads to Đà Lạt, not to a new destination.
	f.geocoder.byQuery["Hồ Tuyền Lâm"] = &discoveryout.GeocodeResult{PlaceID: "g-tuyen-lam", Name: "Hồ Tuyền Lâm",
		Types: []string{"natural_feature"}, Center: entity.GeoPoint{Lat: 11.90, Lng: 108.42}}
	if out, _ := f.uc.LookupDestination(ctx, "Hồ Tuyền Lâm", "vi"); len(out.Destinations) != 1 || out.Destinations[0].Slug != "da-lat" || out.Area != nil {
		t.Fatalf("landmark = %+v", out)
	}
	f.geocoder.byQuery["Việt Nam"] = &discoveryout.GeocodeResult{PlaceID: "g-vn", Name: "Việt Nam", Types: []string{"country"}}
	if out, _ := f.uc.LookupDestination(ctx, "Việt Nam", "vi"); !out.TooBroad || out.Area != nil {
		t.Fatalf("the whole country is too broad: %+v", out)
	}
	f.geocoder.enabled = false
	if out, _ := f.uc.LookupDestination(ctx, "Côn Đảo", "vi"); out.MapSearch || out.Area != nil {
		t.Fatalf("without a key the lookup says so: %+v", out)
	}
}

func TestRequestedDestinationIsPreparedInTheBackground(t *testing.T) {
	f := newFixture()
	f.geocoder.byQuery["Bến Tre"] = benTre
	if _, err := f.uc.RequestDestination(ctx, "user-1", dto.RequestDestinationDto{PlaceID: "g-ben-tre"}); httpStatus(err) != http.StatusNotFound {
		t.Fatalf("a place must be looked up first: %v", err)
	}
	if _, err := f.uc.LookupDestination(ctx, "Bến Tre", "vi"); err != nil {
		t.Fatal(err)
	}
	res, err := f.uc.RequestDestination(ctx, "user-1", dto.RequestDestinationDto{PlaceID: "g-ben-tre"})
	if err != nil || res.Slug != "ben-tre" || res.PrepState != "queued" {
		t.Fatalf("request = %+v %v", res, err)
	}
	d := f.destinations.byID["dest-ben-tre"]
	if !d.IsRequested() || d.Status != entity.DestinationPublished || d.RadiusKm < 8 || d.RadiusKm > 9 || !rules.Contains(d.Bounds, benTre.Center) {
		t.Fatalf("destination = %+v", d)
	}

	// Not plannable, not on the homepage, not in scheduled jobs while it is being prepared.
	if _, err := f.uc.FindPlanningDestination(ctx, "ben-tre"); !errors.Is(err, discoveryin.ErrDestinationNotFound) {
		t.Fatalf("not ready: %v", err)
	}
	if list, _ := f.uc.ListDestinations(ctx, dto.ListDestinationsQueryDto{}); len(list.Items) != 2 {
		t.Fatalf("homepage lists curated destinations only: %+v", list.Items)
	}
	if ov, err := f.uc.GetDestinationOverview(ctx, "ben-tre", "vi"); err != nil || ov.PrepState != "queued" || ov.Origin != "requested" {
		t.Fatalf("overview = %+v %v", ov, err)
	}

	f.google.search[benTreQuery(entity.CategoryAttraction)] = []discoveryout.PlaceDetails{
		{PlaceID: "g-coconut", DisplayName: "Làng nghề kẹo dừa", PrimaryType: "tourist_attraction", Rating: ptr(4.4), UserRatingCount: ptr(300),
			Location: &entity.GeoPoint{Lat: 10.25, Lng: 106.36}},
	}
	worked, err := f.uc.PrepareDestinations(ctx)
	if err != nil || !worked || f.destinations.requests["dest-ben-tre"].PrepState != entity.PrepReady {
		t.Fatalf("prepared = %v %v %+v", worked, err, f.destinations.requests["dest-ben-tre"])
	}
	if f.google.calls != len(rules.DiscoveryQueries) {
		t.Fatalf("places only: %d Google calls", f.google.calls)
	}
	if p, err := f.uc.FindPlanningDestination(ctx, "ben-tre"); err != nil || !p.Requested {
		t.Fatalf("ready to plan: %+v %v", p, err)
	}
	if worked, _ := f.uc.PrepareDestinations(ctx); worked {
		t.Fatal("nothing left to prepare")
	}

	// Asking again returns the same destination; a second traveller's lookup leads to it too.
	if res, err := f.uc.RequestDestination(ctx, "user-2", dto.RequestDestinationDto{PlaceID: "g-ben-tre"}); err != nil || res.Slug != "ben-tre" || res.PrepState != "ready" {
		t.Fatalf("again = %+v %v", res, err)
	}
	if out, _ := f.uc.LookupDestination(ctx, "ben tre", "vi"); len(out.Destinations) != 1 || out.Destinations[0].Origin != "requested" {
		t.Fatalf("found by name now: %+v", out)
	}

	// Scheduled discovery leaves it alone; it is refreshed when people use it and its places are old.
	f.google.calls = 0
	if _, err := f.uc.DiscoverPlaces(ctx, "", true); err != nil {
		t.Fatal(err)
	}
	if f.google.calls != len(rules.DiscoveryQueries) { // Đà Lạt only
		t.Fatalf("scheduled run touched requested destinations: %d calls", f.google.calls)
	}
	later := testNow.Add(26 * 24 * time.Hour)
	f.uc.now = func() time.Time { return later }
	if _, err := f.uc.GetDestinationOverview(ctx, "ben-tre", "vi"); err != nil {
		t.Fatal(err)
	}
	f.google.calls = 0
	if worked, err := f.uc.PrepareDestinations(ctx); err != nil || !worked || f.google.calls == 0 {
		t.Fatalf("viewed and stale: refreshed (%v, %d calls)", err, f.google.calls)
	}
	if f.destinations.requests["dest-ben-tre"].PrepState != entity.PrepReady {
		t.Fatal("a refresh keeps the destination usable")
	}
}

func TestRequestFailuresAndCaps(t *testing.T) {
	f := newFixture()
	f.geocoder.byQuery["Bến Tre"] = benTre
	if _, err := f.uc.LookupDestination(ctx, "Bến Tre", "vi"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.uc.RequestDestination(ctx, "user-1", dto.RequestDestinationDto{PlaceID: "g-ben-tre"}); err != nil {
		t.Fatal(err)
	}
	// Google finds nothing there: failed, and asking again queues it again.
	if _, err := f.uc.PrepareDestinations(ctx); err != nil {
		t.Fatal(err)
	}
	if r := f.destinations.requests["dest-ben-tre"]; r.PrepState != entity.PrepFailed || r.PrepError != "no_places" {
		t.Fatalf("request = %+v", r)
	}
	if res, _ := f.uc.RequestDestination(ctx, "user-1", dto.RequestDestinationDto{PlaceID: "g-ben-tre"}); res.PrepState != "queued" {
		t.Fatalf("requeued = %+v", res)
	}

	// Monthly cap and per-traveller daily limit.
	f.uc.settings.MonthlyRequestCap = 1
	f.geocoder.byQuery["Côn Đảo"] = &discoveryout.GeocodeResult{PlaceID: "g-con-dao", Name: "Côn Đảo", Types: []string{"locality"},
		Center: entity.GeoPoint{Lat: 8.68, Lng: 106.6}, Viewport: entity.GeoBounds{Low: entity.GeoPoint{Lat: 8.6, Lng: 106.5}, High: entity.GeoPoint{Lat: 8.8, Lng: 106.7}}}
	if _, err := f.uc.LookupDestination(ctx, "Côn Đảo", "vi"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.uc.RequestDestination(ctx, "user-2", dto.RequestDestinationDto{PlaceID: "g-con-dao"}); httpStatus(err) != http.StatusTooManyRequests {
		t.Fatalf("monthly cap: %v", err)
	}
	f.uc.settings.MonthlyRequestCap, f.uc.settings.DailyRequestsPerUser = 50, 1
	if _, err := f.uc.RequestDestination(ctx, "user-1", dto.RequestDestinationDto{PlaceID: "g-con-dao"}); httpStatus(err) != http.StatusTooManyRequests {
		t.Fatalf("per-user limit: %v", err)
	}
	if res, err := f.uc.RequestDestination(ctx, "user-2", dto.RequestDestinationDto{PlaceID: "g-con-dao"}); err != nil || res.Slug != "con-dao" {
		t.Fatalf("another traveller may: %+v %v", res, err)
	}
}

func TestRequestedCoordinatesAreRefreshedBeforeTheyExpire(t *testing.T) {
	f := newFixture()
	f.geocoder.byQuery["Bến Tre"] = benTre
	_, _ = f.uc.LookupDestination(ctx, "Bến Tre", "vi")
	if _, err := f.uc.RequestDestination(ctx, "user-1", dto.RequestDestinationDto{PlaceID: "g-ben-tre"}); err != nil {
		t.Fatal(err)
	}
	moved := *benTre
	moved.Center = entity.GeoPoint{Lat: 10.2401, Lng: 106.3702}
	f.geocoder.byPlace["g-ben-tre"] = &moved
	later := testNow.Add(rules.GeoTTL - 2*24*time.Hour)
	f.uc.now = func() time.Time { return later }
	if _, err := f.uc.PrepareDestinations(ctx); err != nil {
		t.Fatal(err)
	}
	r := f.destinations.requests["dest-ben-tre"]
	if !r.GeoFetchedAt.Equal(later) || !r.GeoExpiresAt.Equal(later.Add(rules.GeoTTL)) || f.destinations.byID["dest-ben-tre"].Center != moved.Center {
		t.Fatalf("refreshed = %+v", r)
	}
	if _, ok := f.destinations.geocodes["bentre"]; !ok {
		t.Fatal("the cached search is still within 30 days")
	}
	after := testNow.Add(rules.GeoTTL + time.Hour)
	f.uc.now = func() time.Time { return after }
	if _, err := f.uc.PrepareDestinations(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.destinations.geocodes["bentre"]; ok {
		t.Fatal("expired geocoding results are purged")
	}
}
