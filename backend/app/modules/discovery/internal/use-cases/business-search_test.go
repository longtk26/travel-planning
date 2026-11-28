package usecases

import (
	"errors"
	"testing"

	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
)

func TestSearchBusinessesIsReservedAndCapped(t *testing.T) {
	f := newFixture()
	closed := "CLOSED_PERMANENTLY"
	f.google.businesses = map[string][]discoveryout.BusinessDetails{
		"thuê xe máy Đà Lạt": {{PlaceID: "g-1", DisplayName: "Xe máy A", NationalPhone: "0901 234 567"}, {PlaceID: "g-2", BusinessStatus: &closed}},
	}
	got, err := f.uc.SearchBusinesses(ctx, "dest-da-lat", "thuê xe máy Đà Lạt", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Phone != "0901 234 567" || !got[1].ClosedPermanent {
		t.Fatalf("businesses = %+v", got)
	}
	if f.usage.count(discoveryout.SKUTextSearchEnterprise) != 1 {
		t.Fatal("the call must be reserved against the Text Search cap")
	}

	f.uc.settings.MonthlyCaps[discoveryout.SKUTextSearchEnterprise] = 1
	if _, err := f.uc.SearchBusinesses(ctx, "dest-da-lat", "x", 10); !errors.Is(err, discoveryin.ErrGoogleQuota) {
		t.Fatalf("want ErrGoogleQuota at the cap, got %v", err)
	}
	f.google.enabled = false
	if _, err := f.uc.SearchBusinesses(ctx, "dest-da-lat", "x", 10); !errors.Is(err, discoveryin.ErrGoogleDisabled) {
		t.Fatalf("want ErrGoogleDisabled, got %v", err)
	}
}
