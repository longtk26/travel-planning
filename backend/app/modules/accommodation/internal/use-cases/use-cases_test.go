package usecases

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/dto"
	stayin "github.com/longtk26/travel-planning/backend/app/modules/accommodation/ports/in"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

var ctx = context.Background()

func status(err error) int {
	var appErr *exceptions.AppError
	if errors.As(err, &appErr) {
		return appErr.Status
	}
	return 0
}

func areaSeed() dto.AccommodationSeedDto {
	l := func(s string) dto.LocalizedSeedDto { return dto.LocalizedSeedDto{Vi: s, En: s} }
	prices := map[string][2]int64{"budget": {300_000, 500_000}, "mid": {700_000, 1_400_000}, "premium": {1_800_000, 3_800_000}}
	return dto.AccommodationSeedDto{Destinations: []dto.DestinationAreasSeedDto{{Destination: "da-lat", Areas: []dto.AreaSeedDto{
		{Code: "center", Name: l("Trung tâm"), Lat: 11.940, Lng: 108.440, RadiusKm: 1.5, Pros: []string{"walkable"}, Types: []string{"hotel"}, PricePerNight: prices},
		{Code: "lake", Name: l("Hồ Tuyền Lâm"), Lat: 11.900, Lng: 108.430, RadiusKm: 3, Pros: []string{"quiet"}, Types: []string{"resort"}, PricePerNight: prices},
	}}}}
}

func biz(id, name, primary string, lat, lng, rating float64, n int) discoveryin.Business {
	return discoveryin.Business{GooglePlaceID: id, Name: name, PrimaryType: primary, Phone: "0901234567",
		Location: &discoveryin.GeoPoint{Lat: lat, Lng: lng}, Rating: &rating, UserRatingCount: &n}
}

func seeded(t *testing.T) *testEnv {
	t.Helper()
	env := newEnv()
	if _, err := env.uc.SeedAreas(ctx, areaSeed()); err != nil {
		t.Fatal(err)
	}
	env.discovery.results["khách sạn Đà Lạt"] = []discoveryin.Business{
		biz("g-center", "Center Hotel", "hotel", 11.941, 108.441, 4.6, 900),
		biz("g-lake", "Lake Hotel", "hotel", 11.901, 108.431, 4.6, 900),
		biz("g-cafe", "Cafe Homestay", "restaurant", 11.94, 108.44, 4.9, 50),
	}
	env.discovery.results["villa nguyên căn Đà Lạt"] = []discoveryin.Business{biz("g-villa", "Pine Villa", "lodging", 11.95, 108.45, 4.7, 300)}
	env.discovery.results["hostel Đà Lạt"] = []discoveryin.Business{biz("g-hostel", "Pine Hostel", "bed_and_breakfast", 11.942, 108.439, 4.5, 400)}
	res, err := env.uc.DiscoverStays(ctx, "da-lat", false)
	if err != nil {
		t.Fatal(err)
	}
	if row := res.Destinations[0]; row.Status != "discovered" || row.Calls != 6 || row.Created != 4 || row.Rejected != 1 {
		t.Fatalf("discovery row = %+v", row)
	}
	return env
}

func TestSeedAreasRejectsBadFile(t *testing.T) {
	env := newEnv()
	bad := areaSeed()
	bad.Destinations[0].Areas[0].Pros = []string{"magic"}
	bad.Destinations[0].Areas[1].PricePerNight = map[string][2]int64{"mid": {2, 1}}
	_, err := env.uc.SeedAreas(ctx, bad)
	if status(err) != http.StatusBadRequest || !strings.Contains(err.Error(), "magic") || !strings.Contains(err.Error(), "price_per_night") {
		t.Fatalf("want 400 naming both problems, got %v", err)
	}
	if len(env.areas.byDest) != 0 {
		t.Fatal("nothing is written when the seed is invalid")
	}
}

func TestRecommendRanksAreasByTheItineraryAndPricesTheGroup(t *testing.T) {
	env := seeded(t)
	// An itinerary around the lake: the lake area wins and so does the lake hotel.
	lakeStops := [][]stayin.GeoPoint{{{Lat: 11.899, Lng: 108.429}, {Lat: 11.903, Lng: 108.433}}}
	rec, err := env.uc.Recommend(ctx, dalat.ID, stayin.TripQuery{PartySize: 2, Nights: 2, Budget: "mid", DayStops: lakeStops})
	if err != nil {
		t.Fatal(err)
	}
	if rec.Areas[0].Code != "lake" || !rec.Areas[0].Recommended || rec.Areas[0].KmPerDay == nil {
		t.Fatalf("areas = %+v", rec.Areas)
	}
	var lake, center *stayin.Stay
	for i := range rec.Stays {
		switch rec.Stays[i].Name {
		case "Lake Hotel":
			lake = &rec.Stays[i]
		case "Center Hotel":
			center = &rec.Stays[i]
		}
	}
	if lake == nil || center == nil || !lake.Recommended || lake.Area == nil || lake.Area.Code != "lake" {
		t.Fatalf("stays = %+v", rec.Stays)
	}
	if !contains(lake.Reasons, "area_fit") {
		t.Errorf("lake hotel reasons %v", lake.Reasons)
	}
	// Mid-budget double room 700k–1.4M × 1 room × 2 nights.
	if o, _ := lake.Option(""); o.Total.Min != 1_400_000 || o.Total.Max != 2_800_000 || !lake.PriceEstimated {
		t.Fatalf("lake option = %+v", o)
	}
	if lake.Location == nil || lake.CheckIn != "14:00" || len(lake.Booking) != 3 {
		t.Fatalf("lake view = %+v", lake)
	}

	// A group of 8 gets the villa first; filters narrow the list.
	rec, _ = env.uc.Recommend(ctx, dalat.ID, stayin.TripQuery{PartySize: 8, Nights: 1, Budget: "mid"})
	if rec.Stays[0].Name != "Pine Villa" {
		t.Errorf("8 people: first = %s", rec.Stays[0].Name)
	}
	rec, _ = env.uc.Recommend(ctx, dalat.ID, stayin.TripQuery{PartySize: 2, Nights: 1, Type: "hostel"})
	if len(rec.Stays) != 1 || rec.Stays[0].Name != "Pine Hostel" || rec.Total != 1 {
		t.Errorf("hostel filter = %+v", rec.Stays)
	}
}

func TestStaysDisappearWhenGoogleContentExpires(t *testing.T) {
	env := seeded(t)
	env.uc.now = func() time.Time { return testNow.Add(31 * 24 * time.Hour) }
	rec, _ := env.uc.Recommend(ctx, dalat.ID, stayin.TripQuery{PartySize: 2, Nights: 1})
	if len(rec.Stays) != 0 {
		t.Fatalf("expired snapshots must hide stays, got %d", len(rec.Stays))
	}
	env.discovery.quotaAt = env.discovery.calls + 1
	res, _ := env.uc.DiscoverStays(ctx, "", false)
	if !res.StoppedByQuota || res.ExpiredDeleted != 4 || env.stays.runs[dalat.ID] != testNow {
		t.Fatalf("quota stop leaves the destination due: %+v", res)
	}
}

func TestFindAndBookingRedirect(t *testing.T) {
	env := seeded(t)
	id := stayID(1)
	if _, err := env.uc.Find(ctx, "other-destination", id, stayin.TripQuery{PartySize: 2, Nights: 1}); !errors.Is(err, stayin.ErrStayNotFound) {
		t.Fatalf("another destination's stay: %v", err)
	}
	trip := "50000000-0000-0000-0000-000000000001"
	link, err := env.uc.BookingRedirect(ctx, id, dto.BookQueryDto{Channel: "agoda", CheckIn: "2026-12-12", CheckOut: "2026-12-14", Adults: 4, Rooms: 2, Trip: trip})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(link, "https://www.agoda.com/search?") || !strings.Contains(link, "cid=777") || !strings.Contains(link, "checkIn=2026-12-12") {
		t.Fatalf("link = %s", link)
	}
	if len(env.stays.clicks) != 1 || env.stays.clicks[0].channel != "agoda" || !env.stays.clicks[0].affiliate || *env.stays.clicks[0].trip != trip {
		t.Fatalf("clicks = %+v", env.stays.clicks)
	}
	if _, err := env.uc.BookingRedirect(ctx, "not-a-uuid", dto.BookQueryDto{Channel: "agoda"}); status(err) != http.StatusNotFound {
		t.Fatalf("bad id: %v", err)
	}
}

func TestDiscoverWithoutGoogle(t *testing.T) {
	env := newEnv()
	env.discovery.disabled = true
	res, err := env.uc.DiscoverStays(ctx, "", false)
	if err != nil || res.Enabled || len(env.stays.runs) != 0 {
		t.Fatalf("disabled: %+v %v", res, err)
	}
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
