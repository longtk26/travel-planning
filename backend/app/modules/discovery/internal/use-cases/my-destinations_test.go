package usecases

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
)

func (f *fixture) addRequested(slug string, state entity.PrepState) {
	id := "dest-" + slug
	f.destinations.byID[id] = &entity.Destination{
		ID: id, Slug: slug, SlugEn: slug, Name: entity.LocalizedText{Vi: slug, En: slug}, Origin: entity.OriginRequested,
		Status: entity.DestinationPublished, CountryCode: "VN",
	}
	f.destinations.requests[id] = &entity.DestinationRequest{DestinationID: id, GooglePlaceID: "g-" + slug, PrepState: state}
}

func (f *fixture) mine(t *testing.T, user string) []string {
	t.Helper()
	out, err := f.uc.ListMyDestinations(ctx, user, "vi")
	if err != nil || out.Items == nil {
		t.Fatalf("my destinations = %+v %v", out, err)
	}
	slugs := []string{}
	for _, d := range out.Items {
		slugs = append(slugs, d.Slug+":"+d.PrepState)
	}
	return slugs
}

func TestEveryTravellerWhoAsksGetsTheDestinationOnTheirList(t *testing.T) {
	f := newFixture()
	f.geocoder.byQuery["Bến Tre"] = benTre
	if _, err := f.uc.LookupDestination(ctx, "Bến Tre", "vi"); err != nil {
		t.Fatal(err)
	}
	if got := f.mine(t, "user-1"); len(got) != 0 {
		t.Fatalf("searching alone is not remembered: %v", got)
	}
	ask := func(user string) {
		t.Helper()
		if _, err := f.uc.RequestDestination(ctx, user, dto.RequestDestinationDto{PlaceID: "g-ben-tre"}); err != nil {
			t.Fatal(err)
		}
	}
	ask("user-1")
	ask("user-2") // the second one asks for what user-1 already requested
	for _, user := range []string{"user-1", "user-2"} {
		if got := f.mine(t, user); !slices.Equal(got, []string{"ben-tre:queued"}) {
			t.Fatalf("%s: %v", user, got)
		}
	}
	if got := f.mine(t, "user-3"); len(got) != 0 {
		t.Fatalf("other travellers' places stay private: %v", got)
	}
}

func TestRequestSucceedsEvenIfTheListCannotBeSaved(t *testing.T) {
	f := newFixture()
	f.geocoder.byQuery["Bến Tre"] = benTre
	f.destinations.openErr = errors.New("database trouble")
	if _, err := f.uc.LookupDestination(ctx, "Bến Tre", "vi"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if res, err := f.uc.RequestDestination(ctx, "user-1", dto.RequestDestinationDto{PlaceID: "g-ben-tre"}); err != nil || res.Slug != "ben-tre" {
			t.Fatalf("request = %+v %v", res, err)
		}
	}
	if err := f.uc.OpenMyDestination(ctx, "user-1", "ben-tre"); httpStatus(err) != http.StatusInternalServerError {
		t.Fatalf("opening reports it: %v", err)
	}
}

func TestMyDestinationsAreTheLastOpenedRequestedOnes(t *testing.T) {
	f := newFixture()
	for i := range 10 {
		f.addRequested(fmt.Sprintf("p%d", i), entity.PrepReady)
		f.uc.now = func() time.Time { return testNow.Add(time.Duration(i) * time.Minute) }
		if err := f.uc.OpenMyDestination(ctx, "user-1", fmt.Sprintf("p%d", i)); err != nil {
			t.Fatal(err)
		}
	}
	f.uc.now = func() time.Time { return testNow.Add(time.Hour) }
	for _, slug := range []string{"p0", "da-lat"} { // da-lat is curated: it is in the grid already
		if err := f.uc.OpenMyDestination(ctx, "user-1", slug); err != nil {
			t.Fatal(err)
		}
	}
	if _, stored := f.destinations.opened[[2]string{"user-1", "dest-da-lat"}]; stored {
		t.Fatal("opening a curated destination must not be recorded")
	}
	want := []string{"p0:ready", "p9:ready", "p8:ready", "p7:ready", "p6:ready", "p5:ready", "p4:ready", "p3:ready"}
	if got := f.mine(t, "user-1"); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for _, slug := range []string{"nowhere", "draft-city", "hoi-an"} {
		if err := f.uc.OpenMyDestination(ctx, "user-1", slug); httpStatus(err) != http.StatusNotFound {
			t.Fatalf("%s: %v", slug, err)
		}
	}
}

func TestForgettingOnlyChangesOnesOwnList(t *testing.T) {
	f := newFixture()
	f.addRequested("ben-tre", entity.PrepReady)
	for _, user := range []string{"user-1", "user-2"} {
		if err := f.uc.OpenMyDestination(ctx, user, "ben-tre"); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 { // twice: removing again is fine
		if err := f.uc.ForgetMyDestination(ctx, "user-1", "ben-tre"); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.mine(t, "user-1")) != 0 || len(f.mine(t, "user-2")) != 1 || f.destinations.byID["dest-ben-tre"] == nil {
		t.Fatal("only user-1's list changes")
	}
}

func TestTheListNeverTriggersAGoogleRefresh(t *testing.T) {
	f := newFixture()
	f.addRequested("ben-tre", entity.PrepReady)
	old := testNow.Add(-40 * 24 * time.Hour)
	f.destinations.byID["dest-ben-tre"].PlacesDiscoveredAt = &old
	f.destinations.requests["dest-ben-tre"].GeoExpiresAt = testNow.Add(20 * 24 * time.Hour)
	if err := f.uc.OpenMyDestination(ctx, "user-1", "ben-tre"); err != nil {
		t.Fatal(err)
	}
	f.mine(t, "user-1")
	if worked, err := f.uc.PrepareDestinations(ctx); err != nil || worked || f.google.calls != 0 || f.geocoder.calls != 0 {
		t.Fatalf("the list must not cost Google calls: %v %v", worked, err)
	}
	if f.destinations.requests["dest-ben-tre"].LastViewedAt != nil {
		t.Fatal("being on a list is not a view")
	}
}
