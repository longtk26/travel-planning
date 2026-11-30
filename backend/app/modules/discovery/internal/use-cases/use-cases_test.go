package usecases

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
	"github.com/longtk26/travel-planning/backend/pkg/vntime"
)

var ctx = context.Background()

func requireStatus(t *testing.T, err error, status int) {
	t.Helper()
	var appErr *exceptions.AppError
	if !errors.As(err, &appErr) || appErr.Status != status {
		t.Fatalf("err = %v, want AppError with status %d", err, status)
	}
}

func mondayOfficeHours() *entity.OpeningHours {
	return &entity.OpeningHours{Periods: []entity.OpeningPeriod{{
		Open: entity.DayTime{Day: 1, Hour: 7}, Close: &entity.DayTime{Day: 1, Hour: 17},
	}}}
}

// ---------- E1-S1 / E1-S2 ----------

func TestListDestinationsHidesDraftsAndMatchesWithoutDiacritics(t *testing.T) {
	f := newFixture()

	all, err := f.uc.ListDestinations(ctx, dto.ListDestinationsQueryDto{})
	if err != nil {
		t.Fatal(err)
	}
	if len(all.Items) != 2 {
		t.Fatalf("got %d destinations, want published + coming_soon only", len(all.Items))
	}

	for _, q := range []string{"Đà Lạt", "da lat", "dalat"} {
		res, _ := f.uc.ListDestinations(ctx, dto.ListDestinationsQueryDto{Q: q})
		if len(res.Items) != 1 || res.Items[0].Slug != "da-lat" {
			t.Errorf("q=%q returned %+v", q, res.Items)
		}
	}
}

func TestDestinationOverviewOnlyForPublishedAndShowsEligibleTopPlaces(t *testing.T) {
	f := newFixture()
	_, err := f.uc.GetDestinationOverview(ctx, "draft-city", "vi")
	requireStatus(t, err, http.StatusNotFound)
	_, err = f.uc.GetDestinationOverview(ctx, "hoi-an", "vi")
	requireStatus(t, err, http.StatusNotFound)

	// Six highly rated cafés, one museum and one place that is not eligible.
	for i := 0; i < 6; i++ {
		id := fmt.Sprintf("cafe-%d", i)
		f.addPlace(id, "g-"+id, entity.CategoryCafe)
		f.places.scores[id] = entity.PlaceScore{Final: 4.9 - float64(i)/100, Eligible: true}
	}
	f.addPlace("museum", "g-museum", entity.CategoryAttraction)
	f.places.scores["museum"] = entity.PlaceScore{Final: 4.2, Eligible: true}
	f.addPlace("few-reviews", "g-few", entity.CategoryAttraction)
	f.places.scores["few-reviews"] = entity.PlaceScore{Final: 5, Eligible: false}

	// Reachable by the English slug too.
	overview, err := f.uc.GetDestinationOverview(ctx, "dalat", "en")
	if err != nil {
		t.Fatal(err)
	}
	if overview.Name != "Da Lat" || overview.Seo.CanonicalSlug != "dalat" || overview.Seo.Alternates["vi"] != "da-lat" {
		t.Fatalf("unexpected overview %+v", overview)
	}
	if overview.PlaceCount != 8 {
		t.Fatalf("place count = %d, want all visible places", overview.PlaceCount)
	}
	cafes, museum := 0, false
	for _, p := range overview.TopPlaces {
		cafes += map[bool]int{true: 1}[p.Category == "cafe"]
		museum = museum || p.ID == "museum"
		if p.ID == "few-reviews" {
			t.Fatal("top places must only include eligible places")
		}
	}
	if cafes != topPlacesPerCategory || !museum {
		t.Fatalf("top places must be spread across categories: cafes=%d museum=%v", cafes, museum)
	}
}

// ---------- E1-S6 / E1-S7 ----------

func TestListPlacesValidatesDistanceSort(t *testing.T) {
	f := newFixture()
	_, err := f.uc.ListPlaces(ctx, "da-lat", dto.ListPlacesQueryDto{Sort: "distance"})
	requireStatus(t, err, http.StatusBadRequest)

	_, err = f.uc.ListPlaces(ctx, "da-lat", dto.ListPlacesQueryDto{Lat: ptr(11.9)})
	requireStatus(t, err, http.StatusBadRequest)
}

func TestListPlacesBuildsFilterAndComputesOpenNowAndDistance(t *testing.T) {
	f := newFixture()
	f.addPlace("lake", "g-lake", entity.CategoryNature)
	f.places.snapshots["lake"] = &entity.GoogleSnapshot{
		Rating: ptr(4.5), UserRatingCount: ptr(3000), OpeningHours: mondayOfficeHours(),
		Location: &entity.GeoPoint{Lat: 11.9420, Lng: 108.4430}, Photos: []entity.PhotoRef{{Name: "places/g-lake/photos/1"}},
		ExpiresAt: testNow.Add(24 * time.Hour),
	}

	page, err := f.uc.ListPlaces(ctx, "da-lat", dto.ListPlacesQueryDto{
		Category: "nature", Tags: " Sunrise, check-in,,", OpenNow: true, Sort: "distance",
		Lat: ptr(11.9404), Lng: ptr(108.4583), Page: 3, PageSize: 10,
	})
	if err != nil {
		t.Fatal(err)
	}

	got := f.places.lastFilter
	if got.Offset != 20 || got.Limit != 10 || *got.Category != entity.CategoryNature {
		t.Errorf("pagination/category filter = %+v", got)
	}
	if len(got.Tags) != 2 || got.Tags[0] != "sunrise" || got.Tags[1] != "check-in" {
		t.Errorf("tags = %v", got.Tags)
	}
	if got.OpenAtMinuteOfWeek == nil || *got.OpenAtMinuteOfWeek != rules.MinuteOfWeek(testNow, vntime.Location) {
		t.Errorf("open-now minute = %v", got.OpenAtMinuteOfWeek)
	}

	card := page.Items[0]
	if card.OpenNow == nil || !*card.OpenNow {
		t.Error("lake should be open on Monday 09:00")
	}
	if card.DistanceM == nil || *card.DistanceM < 1000 || *card.DistanceM > 2500 {
		t.Errorf("distance = %v, want ~1.6 km", card.DistanceM)
	}
	if card.Attribution == nil || card.PhotoURL == nil || *card.PhotoURL != "/api/v1/places/lake/photos/0" {
		t.Errorf("card must carry Google attribution and proxied photo URL: %+v", card)
	}
	if page.Meta.Page != 3 || page.Meta.PageSize != 10 {
		t.Errorf("meta = %+v", page.Meta)
	}
}

func TestPlaceDetailHidesExpiredGoogleDataAndHiddenPlaces(t *testing.T) {
	f := newFixture()
	id := "8f5c2a52-1d1e-4f43-9a51-0d3b4b1b7a10"
	f.addPlace(id, "g-1", entity.CategoryCafe)
	f.places.snapshots[id] = &entity.GoogleSnapshot{Rating: ptr(4.8), ExpiresAt: testNow.Add(-time.Minute)}

	detail, err := f.uc.GetPlaceDetail(ctx, id, "vi")
	if err != nil {
		t.Fatal(err)
	}
	if detail.Rating != nil || detail.Attribution != nil {
		t.Fatal("expired Google content must never be displayed")
	}
	if detail.GoogleMapsURL == nil {
		t.Fatal("deep link uses the permanently stored place_id")
	}

	_, err = f.uc.GetPlaceDetail(ctx, "not-a-uuid", "vi")
	requireStatus(t, err, http.StatusNotFound)

	f.places.places[id].Hidden = true
	_, err = f.uc.GetPlaceDetail(ctx, id, "vi")
	requireStatus(t, err, http.StatusNotFound)
}

func TestPlacePhotoRespectsDailyBudget(t *testing.T) {
	f := newFixture()
	id := "8f5c2a52-1d1e-4f43-9a51-0d3b4b1b7a11"
	f.addPlace(id, "g-1", entity.CategoryCafe)
	f.places.snapshots[id] = &entity.GoogleSnapshot{Photos: []entity.PhotoRef{{Name: "places/g-1/photos/a"}}, ExpiresAt: testNow.Add(time.Hour)}

	uri, err := f.uc.GetPlacePhotoURL(ctx, id, 0, 0)
	if err != nil || uri != "https://photos.example/places/g-1/photos/a" {
		t.Fatalf("uri=%q err=%v", uri, err)
	}
	_, err = f.uc.GetPlacePhotoURL(ctx, id, 5, 0)
	requireStatus(t, err, http.StatusNotFound)

	f.uc.settings.DailyCallBudget = 1 // already used by the first call
	_, err = f.uc.GetPlacePhotoURL(ctx, id, 0, 0)
	requireStatus(t, err, http.StatusServiceUnavailable)
}

// ---------- E1-S4 ----------

func TestSyncRefreshesSnapshotsHidesClosedPlacesAndRecomputesScores(t *testing.T) {
	f := newFixture()
	f.addPlace("open-cafe", "g-open", entity.CategoryCafe)
	f.addPlace("closed-cafe", "g-closed", entity.CategoryCafe)
	f.addPlace("fresh-cafe", "g-fresh", entity.CategoryCafe)
	f.places.snapshots["fresh-cafe"] = &entity.GoogleSnapshot{Rating: ptr(4.0), UserRatingCount: ptr(100), ExpiresAt: testNow.Add(20 * 24 * time.Hour)}

	f.google.details["g-open"] = &discoveryout.PlaceDetails{
		Rating: ptr(4.6), UserRatingCount: ptr(900), BusinessStatus: ptr("OPERATIONAL"), OpeningHours: mondayOfficeHours(),
	}
	f.google.details["g-closed"] = &discoveryout.PlaceDetails{Rating: ptr(4.9), UserRatingCount: ptr(50), BusinessStatus: ptr(entity.BusinessStatusClosedPermanently)}

	res, err := f.uc.SyncGoogleSnapshots(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if res.Checked != 2 || res.Refreshed != 2 || res.Hidden != 1 || res.GoogleCalls != 2 {
		t.Fatalf("result = %+v (fresh snapshot must not be refetched)", res)
	}

	snap := f.places.snapshots["open-cafe"]
	if !snap.ExpiresAt.Equal(testNow.Add(30*24*time.Hour)) || len(f.places.intervals["open-cafe"]) != 1 {
		t.Fatalf("snapshot not stored with 30-day expiry and opening intervals: %+v", snap)
	}
	closed := f.places.places["closed-cafe"]
	if !closed.Hidden || !closed.NeedsReview {
		t.Fatal("CLOSED_PERMANENTLY place must be hidden and flagged for review")
	}
	if !f.places.scores["open-cafe"].Eligible || f.places.scores["closed-cafe"].Eligible {
		t.Fatalf("scores not recomputed: %+v", f.places.scores)
	}
	if f.usage.count(discoveryout.SKUPlaceDetailsEnterprise) != 2 {
		t.Fatalf("usage = %v", f.usage.calls)
	}
}

func TestSyncStopsWhenDailyBudgetIsReached(t *testing.T) {
	f := newFixture()
	f.uc.settings.DailyCallBudget = 1
	for _, id := range []string{"a", "b", "c"} {
		f.addPlace(id, "g-"+id, entity.CategoryFood)
		f.google.details["g-"+id] = &discoveryout.PlaceDetails{Rating: ptr(4.2), UserRatingCount: ptr(100)}
	}

	res, err := f.uc.SyncGoogleSnapshots(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if res.StoppedByQuota == "" || res.Checked != 1 || f.google.calls != 1 {
		t.Fatalf("result = %+v, google calls = %d", res, f.google.calls)
	}
}

func TestMonthlyFreeCapIsPerSKUAndStopsCallsBeforeTheyHappen(t *testing.T) {
	f := newFixture()
	f.uc.settings.MonthlyCaps[discoveryout.SKUPlaceDetailsEnterprise] = 3
	// 3 Place Details calls already made earlier this billing month (Pacific Time).
	earlier := rules.GoogleBillingDay(testNow).AddDate(0, 0, -2)
	if earlier.Month() != rules.GoogleBillingDay(testNow).Month() {
		t.Fatal("fixture date must stay within one billing month")
	}
	f.usage.calls[earlier.Format("2006-01-02")+"|"+string(discoveryout.SKUPlaceDetailsEnterprise)] = 3

	f.addPlace("cafe", "g-cafe", entity.CategoryCafe)
	f.google.details["g-cafe"] = &discoveryout.PlaceDetails{Rating: ptr(4.5), UserRatingCount: ptr(100)}

	res, err := f.uc.SyncGoogleSnapshots(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.StoppedByQuota, "monthly") || f.google.calls != 0 {
		t.Fatalf("sync must stop before calling Google: %+v, calls=%d", res, f.google.calls)
	}

	// Other SKUs keep their own allowance: a Text Search import still works.
	f.google.search["Cafe X"] = []discoveryout.PlaceDetails{{PlaceID: "g-x", DisplayName: "Cafe X"}}
	imp, err := f.uc.ImportPlaces(ctx, "da-lat", []dto.PlaceImportRowDto{{Line: 2, Query: "Cafe X", Category: "cafe", Tags: []string{"view"}}})
	if err != nil || imp.Created != 1 || imp.GoogleCalls != 1 {
		t.Fatalf("import with a different SKU must still call Google: %+v err=%v", imp, err)
	}

	// Import rows needing the exhausted SKU fall back to curated data with a warning.
	imp, err = f.uc.ImportPlaces(ctx, "da-lat", []dto.PlaceImportRowDto{{Line: 2, Name: "Y", GooglePlaceID: "g-y", Category: "cafe", Tags: []string{"view"}}})
	if err != nil || imp.Created != 1 || imp.GoogleCalls != 0 || len(imp.Warnings) == 0 {
		t.Fatalf("exhausted SKU must not be called: %+v err=%v", imp, err)
	}

	report, err := f.uc.GoogleUsageReport(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range report.SKUs {
		if s.SKU == string(discoveryout.SKUPlaceDetailsEnterprise) && (s.MonthCalls != 3 || *s.Remaining != 0) {
			t.Fatalf("report = %+v", s)
		}
	}
}

func TestSyncDeletesSnapshotOfMissingPlaceAndPurgesExpiredOnes(t *testing.T) {
	f := newFixture()
	f.addPlace("gone", "g-gone", entity.CategoryCafe)
	f.places.snapshots["gone"] = &entity.GoogleSnapshot{Rating: ptr(4.0), ExpiresAt: testNow.Add(time.Hour)}

	res, err := f.uc.SyncGoogleSnapshots(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if res.NotFound != 1 || f.places.snapshots["gone"] != nil || !f.places.places["gone"].NeedsReview {
		t.Fatalf("missing Google place must lose its snapshot and be flagged: %+v", res)
	}
	callsBefore := f.google.calls
	if res, _ = f.uc.SyncGoogleSnapshots(ctx); res.Checked != 0 || f.google.calls != callsBefore {
		t.Fatalf("flagged place must not be retried on every run: %+v", res)
	}

	// Google disabled: nothing is refreshed, but expired content is still deleted (never shown stale).
	f.google.enabled = false
	f.addPlace("stale", "g-stale", entity.CategoryCafe)
	f.places.snapshots["stale"] = &entity.GoogleSnapshot{Rating: ptr(4.7), UserRatingCount: ptr(500), ExpiresAt: testNow.Add(-time.Hour)}
	res, err = f.uc.SyncGoogleSnapshots(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if res.Purged != 1 || f.places.snapshots["stale"] != nil {
		t.Fatalf("expired snapshot not purged: %+v", res)
	}
	if score := f.places.scores["stale"]; score.Rating != nil || score.Eligible {
		t.Fatalf("place must fall back to curated data after purge: %+v", score)
	}
}

// ---------- E1-S3 ----------

func TestImportPlacesResolvesQueriesValidatesRowsAndIsIdempotent(t *testing.T) {
	f := newFixture()
	f.google.search["Hồ Xuân Hương Đà Lạt"] = []discoveryout.PlaceDetails{{
		PlaceID: "g-lake", DisplayName: "Hồ Xuân Hương", FormattedAddress: "Đà Lạt, Lâm Đồng",
		Rating: ptr(4.5), UserRatingCount: ptr(30000),
	}}
	rows := []dto.PlaceImportRowDto{
		{Line: 2, Query: "Hồ Xuân Hương Đà Lạt", Category: "nature", Tags: []string{"walking", "Free"}},
		{Line: 3, Name: "Bánh căn Nhà Chung", Category: "food", Tags: []string{"local-food"}, EditorialBoost: 1},
		{Line: 4, Name: "Bad row", Category: "spa", Tags: nil},
		{Line: 5, Query: "Nowhere", Category: "cafe", Tags: []string{"view"}},
	}

	res, err := f.uc.ImportPlaces(ctx, "da-lat", rows)
	if err != nil {
		t.Fatal(err)
	}
	if res.Created != 2 || res.Skipped != 2 || len(res.Errors) != 2 || res.GoogleCalls != 2 {
		t.Fatalf("result = %+v", res)
	}
	if res.Errors[0].Line != 4 || res.Errors[1].Line != 5 {
		t.Fatalf("errors = %+v", res.Errors)
	}

	lake, err := f.places.FindByGooglePlaceID(ctx, "g-lake")
	if err != nil {
		t.Fatal(err)
	}
	if lake.Name != "Hồ Xuân Hương" || lake.Tags[1] != "free" || f.places.snapshots[lake.ID] == nil {
		t.Fatalf("query row not resolved via Google: %+v", lake)
	}
	if len(f.places.scores) != 2 {
		t.Fatal("import must recompute scores")
	}

	// Re-import without Google: same places are updated, the Google link is kept.
	f.google.enabled = false
	res, err = f.uc.ImportPlaces(ctx, "da-lat", []dto.PlaceImportRowDto{
		{Line: 2, Name: "Hồ Xuân Hương", Category: "nature", Tags: []string{"walking"}, EditorialBoost: 2},
		rows[1],
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Created != 0 || res.Updated != 2 || len(res.Warnings) == 0 {
		t.Fatalf("re-import result = %+v", res)
	}
	if len(f.places.places) != 2 || f.places.places[lake.ID].GooglePlaceID == nil || f.places.places[lake.ID].EditorialBoost != 2 {
		t.Fatalf("re-import must update in place and keep google_place_id: %+v", f.places.places[lake.ID])
	}
}

func TestSeedDestinationsValidatesAndUpserts(t *testing.T) {
	f := newFixture()
	seed := dto.DestinationSeedDto{
		Slug: "sa-pa", SlugEn: "sapa", Name: entity.LocalizedText{Vi: "Sa Pa"}, Status: "coming_soon",
		Bounds: entity.GeoBounds{Low: entity.GeoPoint{Lat: 22.2, Lng: 103.7}, High: entity.GeoPoint{Lat: 22.4, Lng: 103.9}},
	}
	res, err := f.uc.SeedDestinations(ctx, []dto.DestinationSeedDto{seed})
	if err != nil || res.Created != 1 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	res, err = f.uc.SeedDestinations(ctx, []dto.DestinationSeedDto{seed})
	if err != nil || res.Updated != 1 {
		t.Fatalf("second seed must update: res=%+v err=%v", res, err)
	}
	if d, _ := f.destinations.FindBySlug(ctx, "sa-pa"); d.SearchKey == "" {
		t.Fatal("search key must be derived")
	}

	seed.Slug = "Sa Pa"
	if _, err := f.uc.SeedDestinations(ctx, []dto.DestinationSeedDto{seed}); err == nil {
		t.Fatal("invalid slug must be rejected")
	}
}
