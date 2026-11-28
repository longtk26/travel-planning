package usecases

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
)

func query(category entity.PlaceCategory) string {
	for _, q := range rules.DiscoveryQueries {
		if q.Category == category {
			return q.Query + " ở Đà Lạt"
		}
	}
	panic("no query for " + string(category))
}

func found(id, name, primaryType string, types ...string) discoveryout.PlaceDetails {
	return discoveryout.PlaceDetails{
		PlaceID: id, DisplayName: name, FormattedAddress: name + ", Đà Lạt", PrimaryType: primaryType, Types: types,
		Rating: ptr(4.5), UserRatingCount: ptr(500), Location: &entity.GeoPoint{Lat: 11.94, Lng: 108.44},
	}
}

func TestDiscoverPlacesCreatesGooglePlacesAndKeepsCuratedOnes(t *testing.T) {
	f := newFixture()
	curated := f.addPlace("curated-lake", "g-lake", entity.CategoryNature)
	curated.Name, curated.EditorialBoost = "Hồ Xuân Hương (our name)", 2

	f.google.search[query(entity.CategoryAttraction)] = []discoveryout.PlaceDetails{
		found("g-museum", "Bảo tàng Lâm Đồng", "museum", "museum", "tourist_attraction"),
		found("g-hotel", "Khách sạn ABC", "hotel", "lodging"),
		found("g-lake", "Hồ Xuân Hương", "lake", "tourist_attraction"),
	}
	f.google.search[query(entity.CategoryCafe)] = []discoveryout.PlaceDetails{
		found("g-cafe", "Cà phê Tùng", "coffee_shop"),
		found("g-museum", "Bảo tàng Lâm Đồng", "museum"), // duplicate across queries
	}

	res, err := f.uc.DiscoverPlaces(ctx, "da-lat", false)
	if err != nil {
		t.Fatal(err)
	}
	if res.GoogleCalls != len(rules.DiscoveryQueries) {
		t.Fatalf("google calls = %d, want one per category query", res.GoogleCalls)
	}
	row := res.Destinations[0]
	if row.Found != 3 || row.Created != 2 || row.Updated != 1 {
		t.Fatalf("row = %+v (hotel skipped, duplicate counted once, curated lake updated)", row)
	}

	museum, err := f.places.FindByGooglePlaceID(ctx, "g-museum")
	if err != nil {
		t.Fatal(err)
	}
	if museum.Source != entity.SourceGoogle || museum.Category != entity.CategoryAttraction ||
		museum.Name != "Bảo tàng Lâm Đồng" || len(museum.Tags) == 0 || museum.SuggestedDurationMin == nil {
		t.Fatalf("discovered place = %+v", museum)
	}
	cafe, _ := f.places.FindByGooglePlaceID(ctx, "g-cafe")
	if cafe.Category != entity.CategoryCafe {
		t.Fatalf("cafe category = %s", cafe.Category)
	}
	if _, err := f.places.FindByGooglePlaceID(ctx, "g-hotel"); err == nil {
		t.Fatal("hotels must be skipped")
	}

	lake := f.places.places["curated-lake"]
	if lake.Name != "Hồ Xuân Hương (our name)" || lake.EditorialBoost != 2 || lake.Source != entity.SourceCurated {
		t.Fatalf("curated place must keep its editorial fields: %+v", lake)
	}
	if f.places.snapshots["curated-lake"] == nil {
		t.Fatal("curated place still gets a fresh Google snapshot")
	}
	if f.destinations.byID["dest-da-lat"].PlacesDiscoveredAt == nil || len(f.places.scores) != 3 {
		t.Fatal("destination must be marked discovered and scores recomputed")
	}

	// Within the refresh window nothing is fetched again.
	calls := f.google.calls
	res, _ = f.uc.DiscoverPlaces(ctx, "da-lat", false)
	if res.Destinations[0].Skipped != "fresh" || f.google.calls != calls {
		t.Fatalf("fresh destination must be skipped: %+v", res)
	}
}

func TestDiscoverPlacesRefreshesGoogleNamesButStopsAtQuota(t *testing.T) {
	f := newFixture()
	f.google.search[query(entity.CategoryAttraction)] = []discoveryout.PlaceDetails{found("g-1", "Old name", "museum")}
	if _, err := f.uc.DiscoverPlaces(ctx, "da-lat", false); err != nil {
		t.Fatal(err)
	}
	discoveredAt := *f.destinations.byID["dest-da-lat"].PlacesDiscoveredAt

	// Forced refresh: Google renamed the place; discovered places follow Google's name.
	f.google.search[query(entity.CategoryAttraction)] = []discoveryout.PlaceDetails{found("g-1", "New name", "museum")}
	f.uc.now = func() time.Time { return testNow.Add(time.Hour) }
	if _, err := f.uc.DiscoverPlaces(ctx, "da-lat", true); err != nil {
		t.Fatal(err)
	}
	if p, _ := f.places.FindByGooglePlaceID(ctx, "g-1"); p.Name != "New name" {
		t.Fatalf("name = %q, want refreshed Google name", p.Name)
	}

	// Quota reached mid-run: stop, report it, and leave the destination due for the next run.
	f.uc.settings.MonthlyCaps[discoveryout.SKUTextSearchEnterprise] = f.usage.count(discoveryout.SKUTextSearchEnterprise) + 2
	f.uc.now = func() time.Time { return testNow.Add(2 * time.Hour) }
	res, err := f.uc.DiscoverPlaces(ctx, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.StoppedByQuota, "monthly") || res.GoogleCalls != 2 {
		t.Fatalf("result = %+v", res)
	}
	if got := *f.destinations.byID["dest-da-lat"].PlacesDiscoveredAt; !got.Equal(discoveredAt.Add(time.Hour)) {
		t.Fatalf("a stopped run must not mark the destination discovered (got %v)", got)
	}
}

func TestDiscoverPlacesNeedsGoogle(t *testing.T) {
	f := newFixture()
	f.google.enabled = false
	if _, err := f.uc.DiscoverPlaces(ctx, "", false); !errors.Is(err, discoveryout.ErrNotConfigured) {
		t.Fatalf("err = %v", err)
	}
}
