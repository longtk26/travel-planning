package usecases

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

func status(err error) int {
	var appErr *exceptions.AppError
	if errors.As(err, &appErr) {
		return appErr.Status
	}
	return 0
}

func seed() dto.TransportSeedDto {
	l := func(s string) dto.LocalizedSeedDto { return dto.LocalizedSeedDto{Vi: s, En: s} }
	return dto.TransportSeedDto{
		Providers: []dto.ProviderSeedDto{
			{Slug: "futa", Type: "bus_operator", Name: "FUTA", Phone: "1900 6067", Website: "https://futabus.vn"},
			{Slug: "grab", Type: "ride_hailing", Name: "Grab", AppURL: "grab://open?dropOffKeywords={name}"},
		},
		Destinations: []dto.DestinationTransportSeedDto{{
			Destination: "da-lat",
			Profile:     dto.ProfileSeedDto{Warnings: []string{"steep_passes"}, RainyMonths: []int{6, 7}, ProviderSlugs: []string{"grab"}},
			ArrivalPoints: []dto.ArrivalPointSeedDto{{Code: "bus", Kind: "bus_station", Name: l("Bến xe"), Lat: 11.93, Lng: 108.44,
				Transfers: []dto.TransferSeedDto{{Mode: "taxi", Minutes: 15, PriceMinVnd: 50_000, PriceMaxVnd: 70_000, PriceUnit: "per_vehicle"}}}},
			Routes: []dto.RouteSeedDto{{Slug: "hcm-da-lat-bus", Origin: "hcm", Mode: "sleeper_bus", DurationMin: 420,
				DeparturesOut: []string{"22:00", "07:00"}, DeparturesBack: []string{"21:00"}, PriceMinVnd: 250_000, PriceMaxVnd: 350_000,
				ArrivalPoint: "bus", Pros: []string{"saves_hotel_night"}, Providers: []string{"futa"}}},
		}},
	}
}

func TestSeedRejectsTheWholeFileOnAnyError(t *testing.T) {
	env := newEnv()
	bad := seed()
	bad.Destinations[0].Routes[0].ArrivalPoint = "nowhere"
	bad.Destinations[0].Routes[0].Pros = []string{"magic"}
	bad.Destinations = append(bad.Destinations, dto.DestinationTransportSeedDto{Destination: "atlantis"})
	_, err := env.uc.SeedTransport(context.Background(), bad)
	if status(err) != http.StatusBadRequest {
		t.Fatalf("want 400, got %v", err)
	}
	for _, want := range []string{"nowhere", "magic", "atlantis"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should mention %q: %v", want, err)
		}
	}
	if len(env.catalog.catalogs) != 0 || len(env.providers.curated) != 0 {
		t.Fatal("nothing may be written when the seed is invalid")
	}
}

func TestGuideFromSeed(t *testing.T) {
	env := newEnv()
	if _, err := env.uc.SeedTransport(context.Background(), seed()); err != nil {
		t.Fatal(err)
	}
	g, err := env.uc.GetGuide(context.Background(), "dalat", "hcm", "en")
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Intercity) != 1 || g.Destination.Name != "Da Lat" {
		t.Fatalf("guide = %+v", g)
	}
	bus := g.Intercity[0]
	if bus.DeparturesOut[0].Time != "07:00" || bus.DeparturesOut[1].ArriveTime != "05:00" || bus.DeparturesOut[1].DayOffset != 1 {
		t.Fatalf("departures sorted with arrivals: %+v", bus.DeparturesOut)
	}
	if !bus.NeedsReview || bus.ArrivalPoint == nil || len(bus.Providers) != 1 || bus.Providers[0].Dial != "19006067" {
		t.Fatalf("bus option = %+v", bus)
	}
	if len(g.RideApps) != 1 || g.RideApps[0].Name != "Grab" {
		t.Fatalf("ride apps = %+v", g.RideApps)
	}
	if none, _ := env.uc.GetGuide(context.Background(), "dalat", "other", "vi"); len(none.Intercity) != 0 || !contains(none.Origins, "hcm") {
		t.Fatalf("origin without routes: %+v", none)
	}
	if _, err := env.uc.GetGuide(context.Background(), "atlantis", "hcm", "vi"); status(err) != http.StatusNotFound {
		t.Fatalf("unknown destination: %v", err)
	}
}

func biz(id, phone, primary string, rating float64, count int) discoveryin.Business {
	return discoveryin.Business{GooglePlaceID: id, Name: "Shop " + id, Phone: phone, PrimaryType: primary, Rating: &rating, UserRatingCount: &count}
}

func TestDiscoverProvidersFiltersAndRanks(t *testing.T) {
	env := newEnv()
	env.discovery.results["thuê xe máy Đà Lạt"] = []discoveryin.Business{
		biz("a", "0901 234 567", "car_rental", 4.6, 800),
		biz("b", "", "car_rental", 5, 10),             // no phone
		biz("c", "0263 3822 222", "hotel", 4.9, 2000), // a hotel
		biz("d", "0912 000 111", "", 5, 3),
	}
	env.discovery.results["thuê xe du lịch có tài xế Đà Lạt"] = []discoveryin.Business{biz("a", "0901 234 567", "car_rental", 4.6, 800)}

	res, err := env.uc.DiscoverProviders(context.Background(), "da-lat", false)
	if err != nil {
		t.Fatal(err)
	}
	row := res.Destinations[0]
	if row.Status != "discovered" || row.Calls != 3 || row.Created != 2 || row.Rejected != 2 {
		t.Fatalf("row = %+v", row)
	}
	g, _ := env.uc.GetGuide(context.Background(), "da-lat", "", "vi")
	if len(g.Rentals) != 2 || g.Rentals[0].Name != "Shop a" || g.Rentals[0].Type != "motorbike_rental" {
		t.Fatalf("rentals ranked by reviews, first query keeps its type: %+v", g.Rentals)
	}
	if g.Rentals[0].ZaloURL != "https://zalo.me/0901234567" || g.Attribution == nil {
		t.Fatalf("zalo link and Google attribution expected: %+v", g.Rentals[0])
	}

	again, _ := env.uc.DiscoverProviders(context.Background(), "da-lat", false)
	if again.Destinations[0].Status != "skipped_fresh" {
		t.Fatalf("fresh destination must be skipped, got %+v", again.Destinations[0])
	}

	// After 30 days the Google content is gone and the providers leave the directory.
	env.uc.now = func() time.Time { return testNow.Add(31 * 24 * time.Hour) }
	env.discovery.quotaAt = len(env.discovery.calls) + 1
	res, _ = env.uc.DiscoverProviders(context.Background(), "", false)
	if !res.StoppedByQuota || res.ExpiredDeleted != 2 {
		t.Fatalf("quota stop + expired cleanup expected: %+v", res)
	}
	if g, _ := env.uc.GetGuide(context.Background(), "da-lat", "", "vi"); len(g.Rentals) != 0 {
		t.Fatalf("expired providers must not be listed: %+v", g.Rentals)
	}
	if _, ok := env.providers.runs[dalat.ID]; !ok || env.providers.runs[dalat.ID] != testNow {
		t.Fatal("a run stopped by the quota must not mark the destination as discovered")
	}
}

func TestDiscoverProvidersWithoutGoogle(t *testing.T) {
	env := newEnv()
	env.discovery.disabled = true
	res, err := env.uc.DiscoverProviders(context.Background(), "", false)
	if err != nil || res.Enabled {
		t.Fatalf("want a disabled result, got %+v %v", res, err)
	}
	if len(env.providers.runs) != 0 {
		t.Fatal("nothing is marked discovered without Google")
	}
}
